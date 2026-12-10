package judge

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// Input is a normalized hook call.
type Input struct {
	// Post is true for the call after the tool ran (PostToolUse).
	Post    bool
	Session string
	Command string
	Cwd     string
}

// Decision is the hook's answer.
type Decision struct {
	// Deny refuses the command with Message.
	Deny    bool
	Message string
	// Context is text handed to the agent after the command ran.
	Context string
}

// Env is what the hook needs from the outside.
type Env struct {
	// Load returns the settings and the enforcement rules of the repository
	// at top.
	Load func(top string) (Settings, []engine.MatchedRule, error)
	// Start starts the background run of a job file.
	Start func(jobFile string) error
}

func allow() Decision                   { return Decision{} }
func deny(msg string) Decision          { return Decision{Deny: true, Message: msg} }
func denyf(f string, a ...any) Decision { return deny(fmt.Sprintf(f, a...)) }

// Hook decides a hook call: it allows anything that is not a push of a
// repository with the judge on, and judges a push in the background.
func Hook(in Input, env Env) Decision {
	if in.Command == "" || !IsPush(in.Command) {
		return allow()
	}
	top := gitLine(CommandDir(in.Command, in.Cwd), "rev-parse", "--show-toplevel")
	if top == "" {
		return allow()
	}
	s, rules, err := env.Load(top)
	if err != nil {
		return denyf("Commit judge: cannot read the judge's settings: %v. Fix them, or turn the judge off, then push again.", err)
	}
	if !s.Enabled || s.Skipped {
		return allow()
	}
	store := NewStore(s.StateDir)
	session := in.Session
	if session == "" {
		session = "unknown"
	}
	if in.Post {
		warns := store.TakeWarnings(session, top)
		if len(warns) == 0 {
			return allow()
		}
		return Decision{Context: WarningsText(warns)}
	}
	if IsOverride(in.Command) {
		recordOverride(top, session, in.Command, s, store)
		return allow()
	}
	return pre(top, session, in.Command, s, rules, store, env)
}

// recordOverride marks the overridden HEAD judged with nothing open (the user
// accepted it), forgets the branch's refusals, logs the push and records it as
// a run; a failure is logged and never refuses the push.
func recordOverride(top, session, command string, s Settings, store *Store) {
	branch := gitLine(top, "symbolic-ref", "--short", "HEAD")
	violations := 0
	if branch != "" {
		judged := store.Judged(top, branch)
		if judged != nil {
			violations = len(judged.OpenViolations)
		}
		err := store.RememberJudged(top, branch, gitLine(top, "rev-parse", "HEAD"), nil)
		if err != nil {
			store.Log(map[string]any{"top": top, "error": "marking the overridden HEAD judged: " + err.Error()})
		}
		store.ForgetBranchRefusals(top, branch)
	}
	store.Log(map[string]any{"top": top, "project": s.Project, "branch": branch, "session": session, "command": command, "override": violations})
	now := store.Now()
	id, err := NewRunID(now)
	if err != nil {
		store.Log(map[string]any{"top": top, "error": "the override is not recorded: " + err.Error()})
		return
	}
	err = RecordOverride(filepath.Join(store.Dir, "runs"), RunMeta{
		ID: id, Top: top, Project: s.Project, Branch: branch, Session: session, Started: now.UTC(),
		Override: &Override{Command: command, Violations: violations},
	})
	if err != nil {
		store.Log(map[string]any{"top": top, "error": "the override is not recorded: " + err.Error()})
	}
}

func pre(top, session, command string, s Settings, rules []engine.MatchedRule, store *Store, env Env) Decision {
	ctxFiles, missing, err := LoadContext(top, s.ContextPicks)
	if err != nil {
		return denyf("Commit judge: %v.", err)
	}
	m := NewSkillMap(s, rules)
	if m == nil && len(ctxFiles) == 0 {
		store.Log(map[string]any{"top": top, "skipped": "no skill map and no instruction files for this repository"})
		return allow()
	}
	ch, err := PushChange(top, store)
	if err != nil {
		return denyf("Commit judge: cannot judge this push: %v.", err)
	}
	if why := PushTarget(command, ch.Branch); why != "" {
		return deny(why)
	}
	if ch.UpToDate {
		return allow()
	}
	judged := store.Judged(top, ch.Branch)
	if ch.SinceJudged && ch.Base == ch.Head {
		if judged != nil && len(judged.OpenViolations) > 0 {
			return deny(RefusalMessage(judged.OpenViolations))
		}
		return allow()
	}
	port, err := PortOf(top, ch, store)
	if err != nil {
		return denyf("Commit judge: %v.", err)
	}
	refusedOpen := judged != nil && len(judged.OpenViolations) > 0
	if m != nil && !refusedOpen && editsOfExistingPlans(top, ch.Base, ch.Files, m) {
		return allow()
	}
	var files []File
	var skipped []string
	if m == nil {
		files, skipped = RootOnlyFiles(top, ch.Head, ch.Files)
	} else {
		files = PushFiles(top, m, ch.Base, ch.Head, ch.Files)
	}
	if len(files) == 0 {
		// The refused code is still on the branch (its HEAD is an ancestor):
		// a commit of only unjudged files fixes nothing.
		if refusedOpen && ch.SinceJudged {
			return deny(RefusalMessage(judged.OpenViolations))
		}
		return allow()
	}
	var ported *Ported
	if port != nil && !refusedOpen {
		paths := filePaths(files)
		same := PortIdentical(top, ch.Base, ch.Head, port, paths)
		if len(same) == len(files) {
			if err := store.RememberJudged(top, ch.Branch, ch.Head, nil); err != nil {
				return denyf("Commit judge: %v.", err)
			}
			store.Log(map[string]any{"top": top, "skipped": "port of " + port.Label + ", identical"})
			return allow()
		}
		if len(same) > 0 {
			ported = &Ported{Files: same, Source: port.Label}
			var rest []File
			for _, f := range files {
				if !contains(same, f.Path) {
					rest = append(rest, f)
				}
			}
			files = rest
		}
	}
	costs, err := AverageCosts(s.LogFile(), s.CheckerModel, s.CheckerEffort, s.ParentModel, s.ParentEffort)
	if err != nil {
		return denyf("Commit judge: %v; fix the judge settings.", err)
	}
	p, err := PlanPush(top, ch.Base, ch.Head, files, m, s, costs)
	if err != nil {
		return denyf("Commit judge: %v; run the same command again.", err)
	}
	p.Skipped = skipped
	if p.TooBig != "" {
		return denyf("Commit judge: %s's change is %d KB, more than one judge can read well (%d KB): split that file.", p.TooBig, p.TooBigSize/1024, s.MaxDiffBytes/1000)
	}
	return startOrAnswer(top, session, ch, files, p, ported, judgeContext{files: ctxFiles, missing: missing}, s, store, env)
}

// judgeContext is what the root judge reads besides the change, and the
// picks it could not find.
type judgeContext struct {
	files   []ContextFile
	missing []string
}

func filePaths(files []File) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

// editsOfExistingPlans is true when every path is a plan already in base: an
// edit of a plan (a step marked done, an amendment), not new work.
func editsOfExistingPlans(top, base string, paths []string, m *SkillMap) bool {
	if len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if !m.IsPlan(p) {
			return false
		}
		if _, ok := git(top, "cat-file", "-e", base+":"+p); !ok {
			return false
		}
	}
	return true
}

// PushFiles returns the files of a push of base..head with the skills each
// falls under; files gone at head or under no skill are left out. A plan's
// code skills come only from the paths named in the lines the push changes in
// it, never from the rest of the plan: a push touching a large plan would
// otherwise pull in every skill.
func PushFiles(top string, m *SkillMap, base, head string, paths []string) []File {
	var out []File
	for _, p := range paths {
		if _, ok := git(top, "cat-file", "-e", head+":"+p); !ok {
			continue
		}
		text := ""
		if m.IsPlan(p) {
			diff, _ := git(top, "diff", base, head, "--", p)
			text = PlanChangedText(diff)
		}
		if skills := m.SkillsOf(p, text); len(skills) > 0 {
			out = append(out, File{Path: p, Skills: skills})
		}
	}
	return out
}

// lockFiles are the base names of dependency lock files.
var lockFiles = map[string]bool{
	"package-lock.json": true, "pnpm-lock.yaml": true, "yarn.lock": true, "go.sum": true, "Cargo.lock": true,
	"poetry.lock": true, "uv.lock": true, "Gemfile.lock": true, "composer.lock": true,
}

// RootOnlyFiles splits the files of a push still at head into those the root
// judge reads, under no skill, and skipped: lock files, files under a vendor/
// or node_modules/ folder, and files git attributes mark linguist-generated
// or -diff. A lock file cannot be split, so judging it would refuse a push
// that has no way to fit.
func RootOnlyFiles(top, head string, paths []string) ([]File, []string) {
	var present []string
	for _, p := range paths {
		_, ok := git(top, "cat-file", "-e", head+":"+p)
		if ok {
			present = append(present, p)
		}
	}
	generated := generatedPaths(top, present)
	var files []File
	var skipped []string
	for _, p := range present {
		if lockFiles[path.Base(p)] || vendored(p) || generated[p] {
			skipped = append(skipped, p)
			continue
		}
		files = append(files, File{Path: p})
	}
	return files, skipped
}

func vendored(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == "vendor" || seg == "node_modules" {
			return true
		}
	}
	return false
}

// generatedPaths are the paths git attributes mark linguist-generated, or
// -diff (git shows no diff of them).
func generatedPaths(top string, paths []string) map[string]bool {
	out := map[string]bool{}
	if len(paths) == 0 {
		return out
	}
	text, _ := git(top, append([]string{"check-attr", "linguist-generated", "diff", "--"}, paths...)...)
	for _, line := range lines(text) {
		parts := strings.Split(line, ": ")
		if len(parts) != 3 {
			continue
		}
		p, attr, value := parts[0], parts[1], parts[2]
		if (attr == "linguist-generated" && (value == "set" || value == "true")) || (attr == "diff" && value == "unset") {
			out[p] = true
		}
	}
	return out
}

// PlanChangedText is the text of a file diff's added and removed lines, each
// without its +/- mark; the file headers are left out.
func PlanChangedText(fileDiff string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(fileDiff, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ") {
			continue
		}
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			out = append(out, line[1:])
		}
	}
	return strings.Join(out, "\n")
}

// PushPlan is the checkers a push plans, with what they cost.
type PushPlan struct {
	Diff       string
	ByFile     map[string]string
	Skills     []string
	Split      map[string]SkillSplit
	SkillText  []string
	Checkers   []Checker
	Naive      int
	EstUSD     float64
	Costs      Costs
	TooBig     string
	TooBigSize int
	// RootOnly is a plan with no skill map: no checkers, the root judge alone.
	RootOnly bool
	// Skipped are the root-only push's files not judged (RootOnlyFiles).
	Skipped []string
}

// PlanPush plans the fewest checkers of a push of base..head over files.
// With no skill map (m nil) it plans none: the run is the root judge's alone.
func PlanPush(top, base, head string, files []File, m *SkillMap, s Settings, costs Costs) (*PushPlan, error) {
	paths := filePaths(files)
	diff, ok := git(top, append([]string{"diff", base, head, "--"}, paths...)...)
	if !ok {
		return nil, fmt.Errorf("git could not diff %s..%s", base, head)
	}
	p := &PushPlan{Diff: diff, ByFile: DiffByFile(diff), Costs: costs, Split: map[string]SkillSplit{}, RootOnly: m == nil}
	sizeOf := func(path string) int { return len(p.ByFile[path]) }
	groups, tooBig := GroupsOf(paths, sizeOf, s.MaxDiffBytes)
	if tooBig != "" {
		p.TooBig, p.TooBigSize = tooBig, sizeOf(tooBig)
		return p, nil
	}
	if p.RootOnly {
		p.EstUSD = EstimateUSD(nil, costs)
		return p, nil
	}
	var all []string
	for _, f := range files {
		all = append(all, f.Skills...)
	}
	p.Skills = uniqueSorted(all)
	for _, sk := range p.Skills {
		f := SkillFile(sk, s.SkillDirs)
		if f == "" {
			p.SkillText = append(p.SkillText, sk)
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("reading skill %s: %w", sk, err)
		}
		p.SkillText = append(p.SkillText, string(data))
		p.Split[sk] = AspectsOf(sk, string(data))
	}
	fileGroups := make([][]File, len(groups))
	for i, g := range groups {
		for _, f := range files {
			if contains(g, f.Path) {
				fileGroups[i] = append(fileGroups[i], f)
			}
		}
	}
	planSkills := map[string]bool{}
	for _, sk := range s.PlanSkills {
		planSkills[sk] = true
	}
	p.Checkers, p.Naive = BuildCheckers(CheckerInput{
		Groups: fileGroups, Split: p.Split, IsPlan: m.IsPlan, PlanSkills: planSkills, MergeUnder: s.MergeUnderLines,
		LinesOf: func(path string) int { l, _ := ChangedLines(p.ByFile[path]); return len(l) },
	})
	for i := range p.Checkers {
		for _, f := range p.Checkers[i].Files {
			if m.IsPlan(f.Path) {
				p.Checkers[i].Plans = append(p.Checkers[i].Plans, filepath.ToSlash(filepath.Join(top, f.Path)))
			}
		}
	}
	p.EstUSD = EstimateUSD(p.Checkers, costs)
	return p, nil
}

func startOrAnswer(top, session string, ch *Change, files []File, p *PushPlan, ported *Ported, jc judgeContext, s Settings, store *Store, env Env) Decision {
	refusal := store.Refusal(session, top, ch.Branch)
	last := store.LastVerdict(session, top)
	contentKey := VerdictKey(top, p.Diff, files, p.SkillText, jc.files, nil)
	key := contentKey
	switch {
	case last != nil && last.ContentKey == contentKey:
		key = last.VerdictKey
	case refusal != nil:
		key = VerdictKey(top, p.Diff, files, p.SkillText, jc.files, refusal.Violations)
	}
	verdictFile := store.path("verdict-" + key + ".json")
	lockFile := store.path("lock-" + key)
	var stored Verdict
	if store.readJSON("verdict-"+key+".json", &stored) {
		if stored.Verdict == "pass" || stored.Verdict == "fail" {
			blocks, warns := Decide(&stored)
			if err := store.Settle(session, top, ch.Branch, ch.Head, blocks, contentKey, key); err != nil {
				return denyf("Commit judge: %v.", err)
			}
			if len(blocks) > 0 {
				return deny(RefusalMessage(blocks))
			}
			if len(warns) > 0 {
				if err := store.KeepWarnings(session, top, warns); err != nil {
					store.Log(map[string]any{"top": top, "error": "keeping warnings: " + err.Error()})
				}
			}
			return allow()
		}
		os.Remove(verdictFile)
		msg := stored.Message
		if msg == "" {
			msg = "unknown"
		}
		return denyf("Commit judge: the judge gave no readable verdict (%s; see %s). Run the same command again to judge it again.", msg, s.LogFile())
	}
	against := "the skills"
	if p.RootOnly {
		against = "the repository's instruction files"
	}
	if started, alive := lockAlive(lockFile); alive {
		return denyf("Commit judge: still checking this push against %s (started %d s ago). Run the same command again in a minute.", against, int(time.Since(started).Seconds()))
	}
	planLog := map[string]any{"top": top, "session": session, "files": len(files), "naive": p.Naive, "planned": len(p.Checkers), "by_skill": CheckersBySkill(p.Checkers), "est_usd": p.EstUSD}
	if why := BudgetRefusal(p.Checkers, p.EstUSD, files, s.MaxCheckers, s.MaxUSD); why != "" {
		planLog["refused"] = "over budget: a task too big for one push"
		store.Log(planLog)
		return deny(why)
	}
	if err := ensureDir(s.StateDir); err != nil {
		return denyf("Commit judge: creating judge state dir: %v.", err)
	}
	token, err := takeLock(lockFile, JobTimeout(len(p.Checkers), s.Concurrency, s.Timeout))
	if err != nil {
		return denyf("Commit judge: still checking this push against %s. Run the same command again in a minute.", against)
	}
	job, err := writeJob(top, session, ch.Branch, key, ch.Head, files, p, ported, jc, s, store)
	if err != nil {
		releaseLock(lockFile, token)
		return denyf("Commit judge: %v; run the same command again.", err)
	}
	job.VerdictFile, job.LockFile, job.LockToken = verdictFile, lockFile, token
	jobFile := store.path("job-" + key + ".json")
	data, err := json.Marshal(job)
	if err == nil {
		err = os.WriteFile(jobFile, data, 0o644)
	}
	if err != nil {
		releaseLock(lockFile, token)
		return denyf("Commit judge: writing the job: %v; run the same command again.", err)
	}
	if err := env.Start(jobFile); err != nil {
		releaseLock(lockFile, token)
		return denyf("Commit judge: could not start the judge: %v.", err)
	}
	planLog["started"] = len(p.Checkers)
	store.Log(planLog)
	what := "the branch adds"
	if ch.SinceJudged {
		what = "changed since the last judged push"
	}
	if p.RootOnly {
		notJudged := ""
		if len(p.Skipped) > 0 {
			notJudged = fmt.Sprintf(" Not judged: generated or lock files (%s).", strings.Join(p.Skipped, ", "))
		}
		return denyf("Commit judge: root judge only: no files are mapped to skills. Started checking this push (%d files %s) against the repository's instruction files; it takes a few minutes.%s Run the same command again: it then passes, or lists what to fix.", len(files), what, notJudged)
	}
	return denyf("Commit judge: started checking this push (%d files %s, %d checkers and a parent judge) against the skills; it takes a few minutes. Run the same command again: it then passes, or lists what to fix.", len(files), what, len(p.Checkers))
}

// JobTimeout is how long a whole job may run: its checkers in waves of
// concurrency, each wave up to one session's timeout, then the parent's.
func JobTimeout(checkers, concurrency int, timeout time.Duration) time.Duration {
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	waves := (checkers + concurrency - 1) / concurrency
	return time.Duration(waves+1) * timeout
}

// lockInfo is what a lock file holds: who holds it, since when, and until
// when it counts as alive.
type lockInfo struct {
	Token   string `json:"token"`
	Started int64  `json:"started"`
	Expires int64  `json:"expires"`
}

func readLock(lockFile string) (lockInfo, bool) {
	var l lockInfo
	data, err := os.ReadFile(lockFile)
	if err != nil || json.Unmarshal(data, &l) != nil || l.Token == "" {
		return l, false
	}
	return l, true
}

// lockAlive reports whether lockFile is held and not past its own expiry,
// and when it was taken. A lock that cannot be read is held while it is
// newer than DefaultTimeoutMinutes.
func lockAlive(lockFile string) (time.Time, bool) {
	info, err := os.Stat(lockFile)
	if err != nil {
		return time.Time{}, false
	}
	l, ok := readLock(lockFile)
	if !ok {
		return info.ModTime(), time.Since(info.ModTime()) < DefaultTimeoutMinutes*time.Minute
	}
	return time.UnixMilli(l.Started), time.Now().UnixMilli() < l.Expires
}

// takeLock creates the lock file, alive for ttl, and returns its token; a
// lock past its own expiry is a dead one, taken over.
func takeLock(lockFile string, ttl time.Duration) (string, error) {
	if _, alive := lockAlive(lockFile); !alive {
		os.Remove(lockFile)
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("making a lock token: %w", err)
	}
	now := time.Now()
	l := lockInfo{Token: hex.EncodeToString(b), Started: now.UnixMilli(), Expires: now.Add(ttl).UnixMilli()}
	data, err := json.Marshal(l)
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(lockFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return "", err
	}
	return l.Token, nil
}

// releaseLock removes lockFile only while it holds token: a run whose lock
// was taken over leaves the new holder's.
func releaseLock(lockFile, token string) {
	if l, ok := readLock(lockFile); ok && token != "" && l.Token == token {
		os.Remove(lockFile)
	}
}

// writeJob writes each checker's diff (and delta, on a follow-up) and returns
// the job.
func writeJob(top, session, branch, key, head string, files []File, p *PushPlan, ported *Ported, jc judgeContext, s Settings, store *Store) (*Job, error) {
	if err := ensureDir(s.StateDir); err != nil {
		return nil, fmt.Errorf("creating judge state dir: %w", err)
	}
	diffFiles := map[string]string{}
	for i := range p.Checkers {
		c := &p.Checkers[i]
		id := pathsKey(c.Files)
		if _, ok := diffFiles[id]; !ok {
			f := store.path(fmt.Sprintf("change-%s-%d.patch", key, len(diffFiles)))
			if err := os.WriteFile(f, []byte(NumberedDiff(CheckerDiff(c.Files, p.ByFile))), 0o644); err != nil {
				return nil, err
			}
			diffFiles[id] = f
		}
		c.DiffFile = diffFiles[id]
	}
	whole := store.path("change-" + key + ".patch")
	if err := os.WriteFile(whole, []byte(NumberedDiff(p.Diff)), 0o644); err != nil {
		return nil, err
	}
	var principles []Principle
	for _, sk := range p.Skills {
		if t := p.Split[sk].Principles; t != "" {
			principles = append(principles, Principle{Skill: sk, Text: t})
		}
	}
	fu, deltaErr := store.PlanFollowUp(session, top, branch, filePaths(files), key, head)
	if fu != nil {
		data, err := os.ReadFile(fu.DeltaFile)
		if err != nil {
			return nil, err
		}
		// The delta is already numbered; its parts keep their numbers.
		deltaBy := DiffByFile(string(data))
		deltas := map[string]string{}
		for i := range p.Checkers {
			c := &p.Checkers[i]
			if _, ok := deltas[c.DiffFile]; !ok {
				f := store.path(fmt.Sprintf("checker-delta-%s-%d.patch", key, len(deltas)))
				if err := os.WriteFile(f, []byte(CheckerDiff(c.Files, deltaBy)), 0o644); err != nil {
					return nil, err
				}
				deltas[c.DiffFile] = f
			}
			c.DeltaFile = deltas[c.DiffFile]
		}
	}
	readDirs := append(append([]string{}, s.SkillDirs...), s.StateDir)
	runID, err := NewRunID(time.Now())
	if err != nil {
		store.Log(map[string]any{"top": top, "error": "the run is not recorded: " + err.Error()})
	}
	return &Job{
		RunID: runID, Branch: branch,
		Top: top, Project: s.Project, Session: session, Checkers: p.Checkers, FollowUp: fu, DeltaError: deltaErr, ContextMissing: jc.missing, RootOnly: p.RootOnly, SkippedFiles: p.Skipped,
		Parent: ParentInput{
			Policy: s.SeverityPolicy, Top: top, Principles: principles, Context: jc.files, Files: files,
			DiffFile: whole, Ported: ported, RequirePlan: s.RequirePlan, PlanDirs: s.PlanPaths,
		},
		ReadDirs: readDirs, EstUSD: p.EstUSD, CheckerUSD: p.Costs.Checker, ParentUSD: p.Costs.Parent,
		Concurrency: s.Concurrency, Checker: s.CheckerModel, ParentModel: s.ParentModel,
		CheckerEffort: s.CheckerEffort, ParentEffort: s.ParentEffort,
		TimeoutSecs: int(s.Timeout.Seconds()), Bin: s.ClaudeBin,
	}, nil
}

// ErrNotRepo is returned by DryRun outside a git checkout.
var ErrNotRepo = errors.New("not a git checkout")

// DryRunReport is what a push of base..head would plan.
type DryRunReport struct {
	Files    []string       `json:"files"`
	Naive    int            `json:"naive"`
	Checkers int            `json:"checkers"`
	BySkill  map[string]int `json:"by_skill"`
	EstUSD   float64        `json:"est_usd"`
	Refused  bool           `json:"refused"`
	TooBig   string         `json:"too_big,omitempty"`
	// RootOnly is a plan with no skill map: the root judge alone.
	RootOnly bool `json:"root_only,omitempty"`
	// Skipped are the root-only push's files not judged (RootOnlyFiles).
	Skipped []string `json:"skipped,omitempty"`
}

// DryRun plans a push of base..head of the checkout at dir, starting nothing.
func DryRun(dir, base, head string, load func(top string) (Settings, []engine.MatchedRule, error)) (*DryRunReport, error) {
	top := gitLine(dir, "rev-parse", "--show-toplevel")
	if top == "" {
		return nil, ErrNotRepo
	}
	s, rules, err := load(top)
	if err != nil {
		return nil, err
	}
	if s.Skipped {
		return nil, errors.New("this repository is skipped")
	}
	m := NewSkillMap(s, rules)
	out, _ := git(top, "diff", "--name-only", base, head)
	var files []File
	var skipped []string
	if m == nil {
		ctxFiles, _, err := LoadContext(top, s.ContextPicks)
		if err != nil {
			return nil, fmt.Errorf("loading the root judge's context: %w", err)
		}
		if len(ctxFiles) == 0 {
			return nil, errors.New("no skill map and no instruction files for this repository: its pushes are not judged")
		}
		files, skipped = RootOnlyFiles(top, head, lines(out))
	} else {
		files = PushFiles(top, m, base, head, lines(out))
	}
	costs, err := AverageCosts(s.LogFile(), s.CheckerModel, s.CheckerEffort, s.ParentModel, s.ParentEffort)
	if err != nil {
		return nil, fmt.Errorf("estimating the run: %w", err)
	}
	p, err := PlanPush(top, base, head, files, m, s, costs)
	if err != nil {
		return nil, err
	}
	r := &DryRunReport{
		Naive:    p.Naive,
		Checkers: len(p.Checkers),
		BySkill:  CheckersBySkill(p.Checkers),
		EstUSD:   p.EstUSD,
		TooBig:   p.TooBig,
		RootOnly: p.RootOnly,
		Skipped:  skipped,
	}
	for _, f := range files {
		if p.RootOnly {
			r.Files = append(r.Files, f.Path)
			continue
		}
		r.Files = append(r.Files, f.Path+": "+strings.Join(f.Skills, ", "))
	}
	r.Refused = p.TooBig == "" && BudgetRefusal(p.Checkers, p.EstUSD, files, s.MaxCheckers, s.MaxUSD) != ""
	return r, nil
}
