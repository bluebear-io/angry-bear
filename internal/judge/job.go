package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SessionRequest is one model session the judge asks for.
type SessionRequest struct {
	Model  string
	Effort string
	Prompt string
	// Dir is the repository the session reads.
	Dir string
	// ReadDirs are extra directories the session may read (skills, state).
	ReadDirs []string
	// OnEvent, when set, is called for each step the session takes while it
	// runs. A runner that cannot stream never calls it.
	OnEvent func(SessionEvent)
}

// SessionEvent is one step of a running session: a tool call or a block of
// text.
type SessionEvent struct {
	// Kind is EventToolUse or EventText.
	Kind string
	// Tool and Path are set for a tool call: its name and the file or
	// directory it targets.
	Tool, Path string
	// Text is the model's text.
	Text string
}

// SessionResult is a session's answer.
type SessionResult struct {
	// Text is the model's final answer.
	Text string
	// CostUSD is the session's cost when the runner knows it.
	CostUSD *float64
	// Err is set when the session failed.
	Err error
}

// Runner runs one read-only model session. Adapters implement it.
type Runner interface {
	Run(ctx context.Context, req SessionRequest) SessionResult
}

// Job is one background judging of one change.
type Job struct {
	RunID       string      `json:"run_id"`
	Branch      string      `json:"branch"`
	Top         string      `json:"top"`
	Project     string      `json:"project,omitempty"`
	Session     string      `json:"session"`
	Checkers    []Checker   `json:"checkers"`
	Parent      ParentInput `json:"parent"`
	ReadDirs    []string    `json:"read_dirs,omitempty"`
	VerdictFile string      `json:"verdict_file"`
	LockFile    string      `json:"lock_file"`
	LockToken   string      `json:"lock_token"`
	FollowUp    *FollowUp   `json:"follow_up,omitempty"`
	DeltaError  string      `json:"delta_error,omitempty"`
	// RootOnly is a job of a repository with no skill mapping: no checkers,
	// the parent judges the push against the instruction files alone.
	RootOnly bool `json:"root_only,omitempty"`
	// SkippedFiles are the generated, lock and vendored files a root-only
	// job does not judge.
	SkippedFiles []string `json:"skipped_files,omitempty"`
	// ContextMissing are the picked context files absent from the checkout.
	ContextMissing []string `json:"context_missing,omitempty"`
	EstUSD         float64  `json:"est_usd"`
	CheckerUSD     float64  `json:"checker_usd"`
	ParentUSD      float64  `json:"parent_usd"`
	Concurrency    int      `json:"concurrency"`
	Checker        string   `json:"checker_model"`
	ParentModel    string   `json:"parent_model"`
	// CheckerEffort and ParentEffort are the sessions' effort levels.
	CheckerEffort string `json:"checker_effort"`
	ParentEffort  string `json:"parent_effort"`
	TimeoutSecs   int    `json:"timeout_seconds"`
	// Bin is the CLI the runner runs (the agent's).
	Bin string `json:"bin"`
}

type sessionOutcome struct {
	verdict *Verdict
	seconds int
	cost    float64
	// failure is why a session gave no readable verdict.
	failure string
}

// session runs one model session. checker is the checker's index in
// j.Checkers, nil for the parent judge.
func (j *Job) session(ctx context.Context, r Runner, store *Store, rec *Recorder, model, effort, prompt, label string, checker *int, files int) sessionOutcome {
	started := time.Now()
	sctx := ctx
	if j.TimeoutSecs > 0 {
		var cancel context.CancelFunc
		sctx, cancel = context.WithTimeout(ctx, time.Duration(j.TimeoutSecs)*time.Second)
		defer cancel()
	}
	onEvent := func(e SessionEvent) {
		if e.Kind != EventText {
			rec.Emit(RunEvent{Type: e.Kind, Checker: label, CheckerIndex: checker, Tool: e.Tool, Path: e.Path, Text: e.Text})
			return
		}
		var rest []string
		for _, line := range strings.Split(e.Text, "\n") {
			if f, ok := ParseFindingLine(line); ok {
				rec.Emit(RunEvent{Type: EventFinding, Checker: label, CheckerIndex: checker, File: f.File, Line: f.Line, Severity: f.Severity, Summary: f.Summary})
			} else if strings.TrimSpace(line) != "" {
				rest = append(rest, line)
			}
		}
		text := strings.Join(rest, "\n")
		// The final JSON report reaches the run as the verdict, not as text.
		if len(rest) == 0 || (strings.HasPrefix(strings.TrimSpace(text), "{") && ParseVerdict(text) != nil) {
			return
		}
		rec.Emit(RunEvent{Type: EventText, Checker: label, CheckerIndex: checker, Text: text})
	}
	res := r.Run(sctx, SessionRequest{Model: model, Effort: effort, Prompt: prompt, Dir: j.Top, ReadDirs: j.ReadDirs, OnEvent: onEvent})
	out := sessionOutcome{seconds: int(time.Since(started).Seconds())}
	if res.Err == nil {
		out.verdict = ParseVerdict(res.Text)
	}
	fields := map[string]any{"top": j.Top, "session": j.Session, "judge": label, "model": model, "effort": effort, "files": files, "seconds": out.seconds, "follow_up": j.FollowUp != nil}
	if res.CostUSD != nil {
		out.cost = *res.CostUSD
		fields["cost"] = *res.CostUSD
	}
	if j.DeltaError != "" {
		fields["delta_error"] = j.DeltaError
	}
	if out.verdict != nil {
		b, w := Decide(out.verdict)
		fields["verdict"], fields["blocks"], fields["warns"] = out.verdict.Verdict, len(b), len(w)
	} else {
		msg := "no readable verdict"
		if res.Err != nil {
			msg = res.Err.Error()
		}
		out.failure = truncate(msg, 500)
		fields["error"] = out.failure
	}
	store.Log(fields)
	return out
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// RunJob judges one change: the checkers, at most Concurrency at once, then
// the parent judge with all their findings. The parent's verdict is written,
// then the lock released. A checker with no readable answer makes the verdict
// an error and the parent is not run. The waste guard stops the checkers when
// they spend more than WasteFactor times their estimate, or one costs more
// than OneCheckerWasteFactor times the average. A root-only job has no
// checkers: its parent's verdict is an error when the parent costs more than
// OneCheckerWasteFactor times its estimate.
func RunJob(ctx context.Context, j *Job, r Runner, store *Store) {
	defer releaseLock(j.LockFile, j.LockToken)
	if j.RunID == "" {
		id, err := NewRunID(time.Now())
		if err != nil {
			store.Log(map[string]any{"top": j.Top, "error": "run id, the run is not recorded: " + err.Error()})
		}
		j.RunID = id
	}
	var rec *Recorder
	if j.RunID != "" {
		rec = NewRecorder(filepath.Join(store.Dir, "runs"), RunMeta{
			ID: j.RunID, Top: j.Top, Project: j.Project, Branch: j.Branch, Session: j.Session, Started: time.Now().UTC(), Checkers: j.Checkers,
			CheckerModel: j.Checker, ParentModel: j.ParentModel, CheckerEffort: j.CheckerEffort, ParentEffort: j.ParentEffort,
			ContextMissing: j.ContextMissing, RootOnly: j.RootOnly, SkippedFiles: j.SkippedFiles,
		}, store)
	}
	write := func(v Verdict, cost float64) {
		rec.Emit(RunEvent{Type: EventVerdict, Verdict: &v, Cost: cost})
		data, err := json.Marshal(v)
		if err == nil {
			err = os.WriteFile(j.VerdictFile, data, 0o644)
		}
		if err != nil {
			store.Log(map[string]any{"top": j.Top, "error": "writing verdict: " + err.Error()})
		}
	}
	checkerUSD := j.CheckerUSD
	estimate := j.EstUSD - j.ParentUSD
	if estimate < checkerUSD {
		estimate = checkerUSD
	}
	results := make([]*sessionOutcome, len(j.Checkers))
	var mu sync.Mutex
	next, spent, waste := 0, 0.0, ""
	worker := func() {
		for {
			mu.Lock()
			if next >= len(j.Checkers) || waste != "" {
				mu.Unlock()
				return
			}
			i := next
			next++
			mu.Unlock()
			c := j.Checkers[i]
			fu := j.FollowUp
			if fu != nil && c.DeltaFile != "" {
				fu = &FollowUp{Violations: fu.Violations, DeltaFile: c.DeltaFile}
			}
			prompt := CheckerPrompt(j.Parent.Policy, j.Top, c, fu)
			rec.Emit(RunEvent{Type: EventCheckerStarted, Checker: c.Aspect.Name, CheckerIndex: &i})
			out := j.session(ctx, r, store, rec, j.Checker, j.CheckerEffort, prompt, c.Aspect.Name, &i, len(c.Files))
			rec.Emit(RunEvent{Type: EventCheckerDone, Checker: c.Aspect.Name, CheckerIndex: &i, Cost: out.cost, Seconds: out.seconds, Failed: out.verdict == nil, Reason: out.failure})
			mu.Lock()
			results[i] = &out
			spent += out.cost
			switch {
			case waste != "":
			case out.cost > OneCheckerWasteFactor*checkerUSD:
				waste = fmt.Sprintf("the checker of %s cost $%.2f, more than %g times a checker's $%.2f", c.Aspect.Name, out.cost, OneCheckerWasteFactor, checkerUSD)
			case spent > WasteFactor*estimate:
				waste = fmt.Sprintf("the checkers spent $%.2f, more than %g times their estimate of $%.2f", spent, WasteFactor, estimate)
			}
			mu.Unlock()
		}
	}
	n := j.Concurrency
	if n <= 0 {
		n = DefaultConcurrency
	}
	if n > len(j.Checkers) {
		n = len(j.Checkers)
	}
	var wg sync.WaitGroup
	for k := 0; k < n; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker()
		}()
	}
	wg.Wait()

	started, checkerSeconds := 0, 0
	for _, o := range results {
		if o != nil {
			started++
			if o.seconds > checkerSeconds {
				checkerSeconds = o.seconds
			}
		}
	}
	if waste != "" {
		store.Log(map[string]any{"top": j.Top, "session": j.Session, "stopped": "waste", "why": waste, "started": started, "planned": len(j.Checkers), "cost": spent})
		write(Verdict{Verdict: "error", Message: fmt.Sprintf("stopped for waste: %s, after %d of %d checkers. The task is too big for one push: split it into smaller tasks, each its own push, then push again", waste, started, len(j.Checkers))}, spent)
		return
	}
	var unread []string
	var findings []Violation
	for i, o := range results {
		if o == nil || o.verdict == nil {
			unread = append(unread, j.Checkers[i].Aspect.Name)
			continue
		}
		for _, v := range o.verdict.Violations {
			v.Aspect = j.Checkers[i].Aspect.Name
			findings = append(findings, v)
		}
	}
	if len(unread) > 0 {
		write(Verdict{Verdict: "error", Message: fmt.Sprintf("no readable verdict from the checkers of %s after %d s", strings.Join(unread, ", "), checkerSeconds), Seconds: checkerSeconds}, spent)
		return
	}
	prompt := ParentPrompt(j.Parent, findings, j.FollowUp)
	if j.RootOnly {
		prompt = RootOnlyPrompt(j.Parent, j.FollowUp)
	}
	rec.Emit(RunEvent{Type: EventParentStarted})
	parent := j.session(ctx, r, store, rec, j.ParentModel, j.ParentEffort, prompt, "parent", nil, len(j.Parent.Files))
	seconds := checkerSeconds + parent.seconds
	store.Log(map[string]any{"top": j.Top, "session": j.Session, "done": true, "started": started, "planned": len(j.Checkers), "est_usd": j.EstUSD, "cost": spent + parent.cost})
	if j.RootOnly && parent.cost > OneCheckerWasteFactor*j.ParentUSD {
		why := fmt.Sprintf("the root judge cost $%.2f, more than %g times its estimate of $%.2f", parent.cost, OneCheckerWasteFactor, j.ParentUSD)
		store.Log(map[string]any{"top": j.Top, "session": j.Session, "stopped": "waste", "why": why, "cost": parent.cost})
		write(Verdict{Verdict: "error", Message: fmt.Sprintf("stopped for waste: %s. The task is too big for one push: split it into smaller tasks, each its own push, then push again", why), Seconds: seconds}, parent.cost)
		return
	}
	if parent.verdict == nil {
		write(Verdict{Verdict: "error", Message: fmt.Sprintf("no readable verdict from the parent judge after %d s", seconds), Seconds: seconds}, spent+parent.cost)
		return
	}
	v := *parent.verdict
	v.Seconds = seconds
	write(v, spent+parent.cost)
}

// RunJobFile loads a job file, runs it and removes the file.
func RunJobFile(ctx context.Context, path string, r Runner, store *Store) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading job %s: %w", path, err)
	}
	defer os.Remove(path)
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("parsing job %s: %w", path, err)
	}
	RunJob(ctx, &j, r, store)
	return nil
}
