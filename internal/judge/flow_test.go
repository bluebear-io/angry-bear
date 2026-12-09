package judge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreRefusalsAndWarnings(t *testing.T) {
	st := NewStore(t.TempDir())
	v := []Violation{{File: "a.go", Severity: "block", Evidence: "e"}}
	if err := st.RememberRefusal("s1", "/r", "feat", "abc", v); err != nil {
		t.Fatal(err)
	}
	if r := st.Refusal("s1", "/r", "feat"); r == nil || r.Tree != "abc" || len(r.Violations) != 1 {
		t.Errorf("refusal = %+v", r)
	}
	if st.Refusal("s2", "/r", "feat") != nil || st.Refusal("s1", "/other", "feat") != nil || st.Refusal("s1", "/r", "other") != nil {
		t.Error("another session's, repository's or branch's refusal is not this one")
	}
	if err := st.Settle("s1", "/r", "feat", "def", nil, "c", "k"); err != nil {
		t.Fatal(err)
	}
	if st.Refusal("s1", "/r", "feat") != nil {
		t.Error("a pass forgets the refusal")
	}
	if j := st.Judged("/r", "feat"); j == nil || j.Head != "def" || !st.JudgedPass("/r", "def") {
		t.Errorf("a pass records the judged HEAD: %+v", j)
	}
	if lv := st.LastVerdict("s1", "/r"); lv == nil || lv.VerdictKey != "k" {
		t.Errorf("last verdict = %+v", lv)
	}
	if err := st.Settle("s1", "/r", "feat", "ghi", v, "", ""); err != nil {
		t.Fatal(err)
	}
	if st.Refusal("s1", "/r", "feat") == nil || st.JudgedPass("/r", "ghi") {
		t.Error("a block remembers the refusal and its open violations")
	}
	if err := st.KeepWarnings("s1", "/r", v); err != nil {
		t.Fatal(err)
	}
	if len(st.TakeWarnings("s2", "/r")) != 0 {
		t.Error("another session takes no warnings")
	}
	if len(st.TakeWarnings("s1", "/r")) != 1 || len(st.TakeWarnings("s1", "/r")) != 0 {
		t.Error("warnings are taken once")
	}
}

func TestPrompts(t *testing.T) {
	c := Checker{Skill: "go", Aspect: Aspect{Skill: "go", Name: "go: Wrap", Text: "Wrap every error."}, Files: []File{{Path: "a.go"}}, DiffFile: "/s/change.patch", Plans: []string{"/r/docs/p.md"}}
	p := CheckerPrompt("POLICY", "/r", c, nil)
	for _, want := range []string{`"go: Wrap"`, "Wrap every error.", "- a.go", "/s/change.patch", "targeted reads", "POLICY", "Plans and specs (/r/docs/p.md)", LineNumbers} {
		if !strings.Contains(p, want) {
			t.Errorf("checker prompt lacks %q", want)
		}
	}
	fu := CheckerPrompt("POLICY", "/r", c, &FollowUp{DeltaFile: "/s/delta.patch"})
	if !strings.Contains(fu, "Judge only the lines the delta adds") || !strings.Contains(fu, NoNewHunting) {
		t.Error("a follow-up checker judges only the delta, with no new hunting")
	}
	in := ParentInput{Policy: "POLICY", Top: "/r", Principles: []Principle{{Skill: "go", Text: "Keep it simple."}}, Context: []ContextFile{{Path: "CLAUDE.md", Text: "CLAUDE RULES"}, {Path: "docs/style.md", Text: "STYLE RULES"}}, Files: []File{{Path: "a.go", Skills: []string{"go"}}}, DiffFile: "/s/all.patch", Ported: &Ported{Files: []string{"b.go"}, Source: "src a..b"}}
	pp := ParentPrompt(in, []Violation{{File: "a.go", Skill: "go", Rule: "wrap", Why: "bare", Aspect: "go: Wrap"}}, &FollowUp{Violations: []Violation{{File: "old.go", Why: "was bad"}}, DeltaFile: "/s/delta.patch"})
	for _, want := range []string{"[go: Wrap]", "(block)", "### go\nKeep it simple.", "### CLAUDE.md\nCLAUDE RULES", "### docs/style.md\nSTYLE RULES", "This is a follow-up", "old.go", "Not judged here: b.go", "POLICY", `"ask"`, LineNumbers} {
		if !strings.Contains(pp, want) {
			t.Errorf("parent prompt lacks %q", want)
		}
	}
	if strings.Contains(pp, "Wrap every error.") {
		t.Error("the parent holds no detailed rule")
	}
	if strings.Contains(pp, "One push per task") {
		t.Error("the plan step is off by default")
	}
	in.RequirePlan, in.PlanDirs = true, []string{"docs/plans/*.md"}
	if !strings.Contains(ParentPrompt(in, nil, nil), "One push per task") {
		t.Error("require_plan adds the plan step")
	}
	if !strings.Contains(ParentPrompt(ParentInput{}, nil, nil), "(no checker found a violation)") {
		t.Error("no findings is said")
	}
}

func newJob(t *testing.T, checkers int) (*Job, *Store) {
	t.Helper()
	st := NewStore(t.TempDir())
	j := &Job{Top: t.TempDir(), Session: "s", Concurrency: 6, Checker: "claude-sonnet-5-5", ParentModel: "claude-opus-5-5", CheckerEffort: "low", ParentEffort: "high",
		VerdictFile: filepath.Join(st.Dir, "verdict.json"), LockFile: filepath.Join(st.Dir, "lock"),
		CheckerUSD: 0.2, ParentUSD: 0.4, Parent: ParentInput{Policy: DefaultSeverityPolicy}}
	for i := 0; i < checkers; i++ {
		j.Checkers = append(j.Checkers, Checker{Skill: "go", Aspect: Aspect{Name: "go: " + string(rune('a'+i))}, Files: []File{{Path: "a.go"}}})
	}
	j.EstUSD = EstimateUSD(j.Checkers, Costs{Checker: 0.2, Parent: 0.4})
	tok, err := takeLock(j.LockFile, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	j.LockToken = tok
	return j, st
}

func readVerdict(t *testing.T, path string) Verdict {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v Verdict
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestRunJobCheckersThenParent(t *testing.T) {
	j, st := newJob(t, 2)
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		if req.Model == "claude-opus-5-5" {
			if !strings.Contains(req.Prompt, "bare error") {
				return SessionResult{Text: "the parent never saw the findings"}
			}
			return SessionResult{Text: `{"verdict":"fail","violations":[{"file":"a.go","skill":"go","rule":"wrap","why":"bare error","evidence":"line 3","severity":"block"}]}`, CostUSD: cost(0.4)}
		}
		return SessionResult{Text: `{"verdict":"fail","violations":[{"file":"a.go","skill":"go","rule":"wrap","why":"bare error","severity":"block","evidence":"x"}]}`, CostUSD: cost(0.2)}
	}}
	RunJob(context.Background(), j, r, st)
	v := readVerdict(t, j.VerdictFile)
	if v.Verdict != "fail" || len(v.Violations) != 1 {
		t.Errorf("the parent's verdict is written: %+v", v)
	}
	if len(r.calls) != 3 || r.calls[2].Model != "claude-opus-5-5" {
		t.Errorf("two checkers, then the parent: %d calls", len(r.calls))
	}
	for i, c := range r.calls {
		want := "low"
		if c.Model == "claude-opus-5-5" {
			want = "high"
		}
		if c.Effort != want {
			t.Errorf("call %d (%s) has effort %q, want %q", i, c.Model, c.Effort, want)
		}
	}
	if _, err := os.Stat(j.LockFile); !os.IsNotExist(err) {
		t.Error("the lock is released")
	}
	c, err := AverageCosts(st.path("judge.log"), "claude-sonnet-5-5", "low", "claude-opus-5-5", "high")
	if err != nil {
		t.Fatal(err)
	}
	if c.Checker < 0.199 || c.Parent < 0.399 {
		t.Errorf("each session's cost is logged: %+v", c)
	}
}

func TestRunJobUnreadableChecker(t *testing.T) {
	j, st := newJob(t, 2)
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		if strings.Contains(req.Prompt, `"go: a"`) {
			return SessionResult{Err: errors.New("boom")}
		}
		return SessionResult{Text: passJSON}
	}}
	RunJob(context.Background(), j, r, st)
	v := readVerdict(t, j.VerdictFile)
	if v.Verdict != "error" || !strings.Contains(v.Message, "go: a") {
		t.Errorf("an unreadable checker makes an error verdict naming it: %+v", v)
	}
	for _, c := range r.calls {
		if c.Model == "claude-opus-5-5" {
			t.Error("the parent is not run")
		}
	}
}

func TestRunJobParentUnreadable(t *testing.T) {
	j, st := newJob(t, 1)
	RunJob(context.Background(), j, &fakeRunner{answer: func(req SessionRequest) SessionResult {
		if req.Model == "claude-opus-5-5" {
			return SessionResult{Text: "no"}
		}
		return SessionResult{Text: passJSON}
	}}, st)
	if v := readVerdict(t, j.VerdictFile); v.Verdict != "error" || !strings.Contains(v.Message, "parent") {
		t.Errorf("verdict = %+v", v)
	}
}

func TestRunJobConcurrency(t *testing.T) {
	j, st := newJob(t, 10)
	j.Concurrency = 3
	var n int32
	r := &fakeRunner{answer: func(SessionRequest) SessionResult {
		atomic.AddInt32(&n, 1)
		time.Sleep(20 * time.Millisecond)
		return SessionResult{Text: passJSON}
	}}
	RunJob(context.Background(), j, r, st)
	if r.peak > 3 || r.peak < 2 {
		t.Errorf("at most 3 at once, peak %d", r.peak)
	}
	if v := readVerdict(t, j.VerdictFile); v.Verdict != "pass" {
		t.Errorf("verdict = %+v", v)
	}
}

func TestRunJobFirstRunOnAModelIsNotWaste(t *testing.T) {
	j, st := newJob(t, 3)
	j.Checker, j.ParentModel, j.CheckerEffort, j.ParentEffort = "claude-opus-5-5", "claude-opus-5-5", "medium", "medium"
	costs, err := AverageCosts(st.path("judge.log"), j.Checker, j.CheckerEffort, j.ParentModel, j.ParentEffort)
	if err != nil {
		t.Fatal(err)
	}
	j.CheckerUSD, j.ParentUSD, j.EstUSD = costs.Checker, costs.Parent, EstimateUSD(j.Checkers, costs)
	spent := []float64{0.43, 0.43, 0.47}
	var n int32
	r := &fakeRunner{answer: func(SessionRequest) SessionResult {
		return SessionResult{Text: passJSON, CostUSD: cost(spent[atomic.AddInt32(&n, 1)%3])}
	}}
	RunJob(context.Background(), j, r, st)
	if v := readVerdict(t, j.VerdictFile); v.Verdict != "pass" {
		t.Errorf("checkers costing what an Opus 5.5 checker costs, with none logged yet, are not waste: %+v", v)
	}
}

func TestRunJobWasteGuard(t *testing.T) {
	t.Run("one checker far over", func(t *testing.T) {
		j, st := newJob(t, 4)
		j.Concurrency = 1
		r := &fakeRunner{answer: func(SessionRequest) SessionResult { return SessionResult{Text: passJSON, CostUSD: cost(2)} }}
		RunJob(context.Background(), j, r, st)
		v := readVerdict(t, j.VerdictFile)
		if v.Verdict != "error" || !strings.Contains(v.Message, "stopped for waste") || !strings.Contains(v.Message, "after 1 of 4") {
			t.Errorf("verdict = %+v", v)
		}
		if len(r.calls) != 1 {
			t.Errorf("the rest stop and the parent never runs: %d calls", len(r.calls))
		}
	})
	t.Run("checkers over twice their estimate", func(t *testing.T) {
		j, st := newJob(t, 4)
		j.Concurrency = 1
		r := &fakeRunner{answer: func(SessionRequest) SessionResult { return SessionResult{Text: passJSON, CostUSD: cost(0.9)} }}
		RunJob(context.Background(), j, r, st)
		if v := readVerdict(t, j.VerdictFile); !strings.Contains(v.Message, "more than 2 times their estimate") {
			t.Errorf("verdict = %+v", v)
		}
	})
}

func TestRunJobReleasesOnlyItsOwnLock(t *testing.T) {
	j, st := newJob(t, 1)
	j.LockToken = "an-earlier-run"
	RunJob(context.Background(), j, &fakeRunner{answer: func(SessionRequest) SessionResult { return SessionResult{Text: passJSON} }}, st)
	if _, err := os.Stat(j.LockFile); err != nil {
		t.Error("a run whose lock was taken over leaves the new holder's lock")
	}
}

func TestRunJobFile(t *testing.T) {
	j, st := newJob(t, 1)
	path := filepath.Join(st.Dir, "job.json")
	data, _ := json.Marshal(j)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RunJobFile(context.Background(), path, &fakeRunner{answer: func(SessionRequest) SessionResult { return SessionResult{Text: passJSON} }}, st); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("the job file is removed")
	}
	if RunJobFile(context.Background(), path, nil, st) == nil {
		t.Error("a missing job is an error")
	}
}

func TestRunJobRootOnlyVerdict(t *testing.T) {
	j, st := newJob(t, 0)
	j.RootOnly = true
	j.Parent.Context = []ContextFile{{Path: "AGENTS.md", Text: "AGENT RULES"}}
	j.Parent.Files = []File{{Path: "a.go"}}
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		if !strings.Contains(req.Prompt, "AGENT RULES") || strings.Contains(req.Prompt, "checkers' findings") {
			return SessionResult{Text: "the root-only prompt is wrong"}
		}
		return SessionResult{Text: `{"verdict":"fail","violations":[{"file":"a.go","line":1,"skill":"AGENTS.md","rule":"r","why":"w","evidence":"e","severity":"block"}]}`, CostUSD: cost(0.4)}
	}}
	RunJob(context.Background(), j, r, st)
	v := readVerdict(t, j.VerdictFile)
	if blocks, _ := Decide(&v); v.Verdict != "fail" || len(blocks) != 1 || blocks[0].Skill != "AGENTS.md" {
		t.Errorf("got %+v, want the parent's refusal", v)
	}
	if len(r.calls) != 1 || r.calls[0].Model != "claude-opus-5-5" {
		t.Errorf("got %d calls, want only the parent", len(r.calls))
	}
	meta, _, err := ReadRun(filepath.Join(st.Dir, "runs"), j.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !meta.RootOnly {
		t.Error("the run is recorded as root-only")
	}
}

func TestRunJobRootOnlyWasteGuard(t *testing.T) {
	j, st := newJob(t, 0)
	j.RootOnly = true
	RunJob(context.Background(), j, &fakeRunner{answer: func(SessionRequest) SessionResult {
		return SessionResult{Text: passJSON, CostUSD: cost(OneCheckerWasteFactor*j.ParentUSD + 0.01)}
	}}, st)
	if v := readVerdict(t, j.VerdictFile); v.Verdict != "error" || !strings.Contains(v.Message, "stopped for waste") {
		t.Errorf("got %+v, want the parent far over its estimate stopped for waste", v)
	}
}
