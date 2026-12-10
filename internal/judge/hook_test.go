package judge

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// hookEnv records started jobs.
type hookEnv struct {
	s       Settings
	started []string
}

func (h *hookEnv) env() Env {
	return Env{Load: loader(h.s), Start: func(job string) error { h.started = append(h.started, job); return nil }}
}

func (h *hookEnv) push(r *repo, session string) Decision {
	return Hook(Input{Session: session, Command: "git push -u origin feat", Cwd: r.dir}, h.env())
}

func (h *hookEnv) job(t *testing.T) *Job {
	t.Helper()
	data, err := os.ReadFile(h.started[len(h.started)-1])
	if err != nil {
		t.Fatal(err)
	}
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		t.Fatal(err)
	}
	return &j
}

// answer writes the verdict a finished run would have written for the last
// started job, and releases its lock.
func (h *hookEnv) answer(t *testing.T, v string) {
	t.Helper()
	j := h.job(t)
	if err := os.WriteFile(j.VerdictFile, []byte(v), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Remove(j.LockFile)
}

const blockJSON = `{"verdict":"fail","violations":[{"file":"a.go","line":2,"skill":"go","rule":"wrap","why":"bare","evidence":"return err","severity":"block"}]}`

func TestHookAllowsWhatItDoesNotJudge(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	for _, cmd := range []string{"git commit -m x", "ls", ""} {
		if d := Hook(Input{Command: cmd, Cwd: r.dir}, h.env()); d.Deny {
			t.Errorf("%q is not judged: %+v", cmd, d)
		}
	}
	if d := Hook(Input{Command: "git push", Cwd: t.TempDir()}, h.env()); d.Deny {
		t.Error("a push outside a repository is not judged")
	}
	off := &hookEnv{s: testSettings(t)}
	off.s.Enabled = false
	if d := off.push(r, "s"); d.Deny || len(off.started) > 0 {
		t.Error("the judge is off by default")
	}
	none := &hookEnv{s: testSettings(t)}
	none.s.SkillMap = nil
	if d := none.push(r, "s"); d.Deny {
		t.Error("a repository with no skill map is not judged")
	}
	r2 := newRepo(t)
	r2.commit("docs", map[string]string{"notes.txt": "x\n"})
	if d := h.push(r2, "s"); d.Deny {
		t.Errorf("a file no skill covers is not judged: %s", d.Message)
	}
}

func TestHookRefusesAnotherBranch(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	d := Hook(Input{Command: "git push origin main", Cwd: r.dir}, h.env())
	if !d.Deny || !strings.Contains(d.Message, "names main") || len(h.started) > 0 {
		t.Errorf("decision = %+v", d)
	}
}

func TestHookStartsThenAnswersPass(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return nil }\n"})
	h := &hookEnv{s: testSettings(t)}
	d := h.push(r, "s1")
	if !d.Deny || !strings.Contains(d.Message, "started checking this push (1 files the branch adds, 1 checkers") {
		t.Fatalf("the first try starts the judge: %+v", d)
	}
	j := h.job(t)
	if len(j.Checkers) != 1 || j.Checkers[0].Aspect.Name != "go: all 2 aspects" || j.Checker != "claude-sonnet-5-5" || j.ParentModel != "claude-opus-5-5" {
		t.Errorf("job = %+v", j.Checkers)
	}
	diff, _ := os.ReadFile(j.Checkers[0].DiffFile)
	if !strings.Contains(string(diff), "a.go") {
		t.Error("the checker's diff file holds its files")
	}
	if len(j.Parent.Principles) != 1 || j.Parent.Principles[0].Text != "## Principles\nKeep it simple." {
		t.Errorf("the parent gets the principles: %+v", j.Parent.Principles)
	}
	// again while it runs: still checking, nothing new started
	if d := h.push(r, "s1"); !strings.Contains(d.Message, "still checking") || len(h.started) != 1 {
		t.Errorf("a held lock says still checking: %+v", d)
	}
	h.answer(t, `{"verdict":"pass","violations":[{"file":"a.go","skill":"go","rule":"r","why":"style","severity":"warn"}]}`)
	if d := h.push(r, "s1"); d.Deny {
		t.Errorf("a stored pass lets the push run: %+v", d)
	}
	post := Hook(Input{Post: true, Session: "s1", Command: "git push", Cwd: r.dir}, h.env())
	if !strings.Contains(post.Context, "style") {
		t.Errorf("the warnings reach the session after the push: %+v", post)
	}
	if again := Hook(Input{Post: true, Session: "s1", Command: "git push", Cwd: r.dir}, h.env()); again.Context != "" {
		t.Error("warnings are handed over once")
	}
	// the same HEAD pushed again: nothing new, no judge
	if d := h.push(r, "s1"); d.Deny || len(h.started) != 1 {
		t.Error("a push of nothing new runs with no judge")
	}
	// a new commit is judged alone, since the last judged push
	r.commit("more", map[string]string{"b.go": "package a\n"})
	d = h.push(r, "s1")
	if !strings.Contains(d.Message, "changed since the last judged push") {
		t.Errorf("a new commit is judged from the last judged HEAD: %s", d.Message)
	}
	if files := h.job(t).Parent.Files; len(files) != 1 || files[0].Path != "b.go" {
		t.Errorf("only the new commit's files: %+v", files)
	}
}

func TestHookRefusalAndFollowUp(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return err }\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s1")
	h.answer(t, blockJSON)
	d := h.push(r, "s1")
	if !d.Deny || !strings.Contains(d.Message, "FAIL") || !strings.Contains(d.Message, "Evidence: return err") {
		t.Fatalf("a stored block refuses: %+v", d)
	}
	if d := h.push(r, "s1"); !d.Deny || len(h.started) != 1 {
		t.Error("the same HEAD again is refused again, with no new judge")
	}
	r.commit("fix", map[string]string{"a.go": "package a\n\nfunc A() error { return nil }\n"})
	if d := h.push(r, "s1"); !strings.Contains(d.Message, "started checking") {
		t.Fatalf("the fix is judged: %+v", d)
	}
	j := h.job(t)
	if j.FollowUp == nil || len(j.FollowUp.Violations) != 1 || j.Checkers[0].DeltaFile == "" {
		t.Fatalf("the job is a follow-up with its delta: %+v", j.FollowUp)
	}
	delta, _ := os.ReadFile(j.FollowUp.DeltaFile)
	if !strings.Contains(string(delta), "+func A() error { return nil }") {
		t.Errorf("the delta is the refused HEAD to the new HEAD:\n%s", delta)
	}
	h.answer(t, passJSON)
	if d := h.push(r, "s1"); d.Deny {
		t.Errorf("a passed follow-up runs: %+v", d)
	}
	if d := h.push(r, "s1"); d.Deny {
		t.Error("the same command again (the hook's second caller) runs too")
	}
}

func TestHookOverrideAllowsAnOpenRefusalAndRecordsIt(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return err }\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.Project = "acme/widgets"
	h.push(r, "s1")
	h.answer(t, blockJSON)
	d := h.push(r, "s1")
	if !d.Deny || !strings.HasSuffix(d.Message, "To push anyway, ask the user, then run the same command with `-o angry-bear-override`.") {
		t.Fatalf("the refusal ends with how to override: %+v", d)
	}
	r.commit("after the refusal", map[string]string{"c.go": "package a\n\nfunc C() error { return nil }\n"})
	cmd := "git push -u origin feat -o angry-bear-override"
	d = Hook(Input{Session: "s1", Command: cmd, Cwd: r.dir}, h.env())
	if d.Deny {
		t.Fatalf("an override allows the push: %+v", d)
	}
	if len(h.started) != 1 {
		t.Errorf("an override starts no run: %d runs", len(h.started))
	}
	runs, err := ListRuns(filepath.Join(h.s.StateDir, "runs"))
	if err != nil {
		t.Fatal(err)
	}
	var o *RunMeta
	for i := range runs {
		if runs[i].Override != nil {
			o = &runs[i]
		}
	}
	if o == nil {
		t.Fatalf("the override is recorded: %+v", runs)
	}
	if o.Project != "acme/widgets" || o.Branch != "feat" || o.Session != "s1" || o.Override.Command != cmd || o.Override.Violations != 1 || o.Started.IsZero() {
		t.Errorf("override record = %+v %+v", o, o.Override)
	}
	j := st(h).Judged(r.dir, "feat")
	if j == nil || len(j.OpenViolations) != 0 {
		t.Errorf("the override clears the branch's open refusal: %+v", j)
	}
	r.commit("more", map[string]string{"b.go": "package a\n\nfunc B() error { return nil }\n"})
	d = h.push(r, "s2")
	if !d.Deny || !strings.Contains(d.Message, "started checking this push (1 files changed since the last judged push") {
		t.Fatalf("the next push is judged on what is new since the overridden HEAD: %+v", d)
	}
	job := h.job(t)
	if job.FollowUp != nil {
		t.Errorf("the next push is no follow-up of the overridden refusal: %+v", job.FollowUp)
	}
	d = h.push(r, "s1")
	if !strings.Contains(d.Message, "still checking") {
		t.Errorf("the overriding session's refusal is cleared too: %+v", d)
	}
}

func st(h *hookEnv) *Store { return NewStore(h.s.StateDir) }

func TestHookOverrideStartsNoRunOnANewPush(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return nil }\n"})
	h := &hookEnv{s: testSettings(t)}
	d := Hook(Input{Session: "s1", Command: "git push --push-option=angry-bear-override", Cwd: r.dir}, h.env())
	if d.Deny || len(h.started) > 0 {
		t.Errorf("an override neither waits for nor starts a run: %+v, %d runs", d, len(h.started))
	}
	runs, _ := ListRuns(filepath.Join(h.s.StateDir, "runs"))
	if len(runs) != 1 || runs[0].Override == nil || runs[0].Override.Violations != 0 {
		t.Errorf("the override is recorded with no violations: %+v", runs)
	}
	d = h.push(r, "s1")
	if d.Deny || len(h.started) > 0 {
		t.Errorf("the overridden commits are not judged by the next push: %+v, %d runs", d, len(h.started))
	}
}

func TestHookRefusalHoldsWhateverTheNextCommitTouches(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return err }\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s1")
	h.answer(t, blockJSON)
	h.push(r, "s1")
	r.commit("docs", map[string]string{"README.md": "more\n"})
	if d := h.push(r, "s1"); !d.Deny || !strings.Contains(d.Message, "FAIL") {
		t.Errorf("a commit of unjudged files leaves the refusal open: %+v", d)
	}
	runGit(t, r.dir, "commit", "-q", "--allow-empty", "-m", "empty")
	if d := h.push(r, "s1"); !d.Deny || !strings.Contains(d.Message, "FAIL") {
		t.Errorf("an empty commit leaves the refusal open: %+v", d)
	}
	if len(h.started) != 1 {
		t.Errorf("nothing new is judged: %d runs", len(h.started))
	}
}

func TestHookRefusalIsTheBranchs(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return err }\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s1")
	h.answer(t, blockJSON)
	h.push(r, "s1")
	runGit(t, r.dir, "checkout", "-q", "-b", "other", "main")
	r.commit("other", map[string]string{"b.go": "package b\n"})
	d := Hook(Input{Session: "s1", Command: "git push -u origin other", Cwd: r.dir}, h.env())
	if !strings.Contains(d.Message, "started checking") {
		t.Fatalf("the other branch is judged: %+v", d)
	}
	if j := h.job(t); j.FollowUp != nil {
		t.Errorf("another branch is no follow-up of feat's refusal: %+v", j.FollowUp)
	}
}

func TestHookLockOutlivesOneSession(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s1")
	old := time.Now().Add(-20 * time.Minute)
	if err := os.Chtimes(h.job(t).LockFile, old, old); err != nil {
		t.Fatal(err)
	}
	if d := h.push(r, "s1"); !strings.Contains(d.Message, "still checking") || len(h.started) != 1 {
		t.Errorf("a job past one session's timeout but within its own is still running: %+v", d)
	}
}

func TestHookConfigErrorBlocks(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	env := Env{Load: func(string) (Settings, []engine.MatchedRule, error) {
		return Settings{}, nil, errors.New("config.json: bad json")
	}, Start: func(string) error { return nil }}
	d := Hook(Input{Command: "git push", Cwd: r.dir}, env)
	if !d.Deny || !strings.Contains(d.Message, "bad json") {
		t.Errorf("a config the judge cannot read blocks with its error: %+v", d)
	}
}

func TestHookErrorVerdict(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s")
	h.answer(t, `{"verdict":"error","message":"boom"}`)
	if d := h.push(r, "s"); !strings.Contains(d.Message, "no readable verdict (boom") {
		t.Errorf("an error verdict says so: %+v", d)
	}
	if d := h.push(r, "s"); !strings.Contains(d.Message, "started checking") {
		t.Errorf("the same command again judges it again: %+v", d)
	}
}

func TestHookBudgetRefusal(t *testing.T) {
	r := newRepo(t)
	files := map[string]string{}
	for i := 0; i < 300; i++ {
		files["a.go"] += "// line\n"
	}
	r.commit("big", files)
	// by default a big push of one standard is one reviewer, never refused
	big := &hookEnv{s: testSettings(t)}
	if d := big.push(r, "s"); !strings.Contains(d.Message, "started checking this push (1 files the branch adds, 1 checkers") {
		t.Fatalf("the hook judges a big push of one standard with one reviewer: %+v", d)
	}
	if j := big.job(t); len(j.Checkers) != 1 || j.Checkers[0].Aspect.Name != "go: all 2 aspects" {
		t.Errorf("one reviewer holding all its aspects: %+v", j.Checkers)
	}
	// per-aspect splitting, when configured, still meets the checker limit
	h := &hookEnv{s: testSettings(t)}
	h.s.MaxCheckers = 1
	h.s.MergeUnderLines = 200
	d := h.push(r, "s")
	if !d.Deny || !strings.Contains(d.Message, "too big for one push") || len(h.started) != 0 {
		t.Errorf("over the budget: refused, nothing started: %+v", d)
	}
	log, _ := os.ReadFile(h.s.LogFile())
	if !strings.Contains(string(log), "over budget") {
		t.Error("the refusal is logged")
	}
}

func TestHookTooBigFile(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": strings.Repeat("// x\n", 100)})
	h := &hookEnv{s: testSettings(t)}
	h.s.MaxDiffBytes = 50
	if d := h.push(r, "s"); !strings.Contains(d.Message, "split that file") {
		t.Errorf("a file over the diff limit: %+v", d)
	}
}

func TestHookPlanEdits(t *testing.T) {
	r := newRepo(t)
	h := &hookEnv{s: testSettings(t)}
	h.s.PlanPaths = []string{"docs/plans/*.md"}
	h.s.PlanSkills = []string{"go"}
	runGit(t, r.dir, "checkout", "-q", "main")
	r.commit("plan", map[string]string{"docs/plans/p.md": "# Plan\n- [ ] step\n"})
	runGit(t, r.dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runGit(t, r.dir, "checkout", "-q", "-b", "done")
	r.commit("tick", map[string]string{"docs/plans/p.md": "# Plan\n- [x] step\n"})
	d := Hook(Input{Command: "git push", Cwd: r.dir}, h.env())
	if d.Deny {
		t.Errorf("an edit of a plan already in the base runs with no judge: %+v", d)
	}
	r.commit("new plan", map[string]string{"docs/plans/q.md": "# Q\nEdit `a.go`.\n"})
	d = Hook(Input{Command: "git push", Cwd: r.dir}, h.env())
	if !strings.Contains(d.Message, "started checking") {
		t.Fatalf("a new plan is judged: %+v", d)
	}
	// a later edit naming no path gets no code skill from the plan's old lines
	r.commit("words", map[string]string{"docs/plans/q.md": "# Q\nEdit `a.go`.\nMore words.\n"})
	ps := h.s
	ps.PlanSkills = []string{"plans"}
	files := PushFiles(r.dir, NewSkillMap(ps, nil), "HEAD~1", "HEAD", []string{"docs/plans/q.md"})
	if len(files) != 1 || !reflect.DeepEqual(files[0].Skills, []string{"plans"}) {
		t.Errorf("a plan's skills come from the lines the push changes, not the plan's `a.go`: %+v", files)
	}
	if plans := h.job(t).Checkers[0].Plans; len(plans) != 2 || !strings.HasSuffix(plans[1], "docs/plans/q.md") {
		t.Errorf("the checker is told which files are plans: %v", plans)
	}
}

func TestHookPortOf(t *testing.T) {
	src := newRepo(t)
	base := runGit(t, src.dir, "rev-parse", "HEAD")
	head := src.commit("feature", map[string]string{"a.go": "package a\n\nvar X = 1\n"})
	h := &hookEnv{s: testSettings(t)}

	dst := newRepo(t)
	dst.commit("port\n\nPort-of: "+src.dir+" "+base[:12]+".."+head[:12], map[string]string{"a.go": "package a\n\nvar X = 1\n"})
	d := Hook(Input{Command: "git push", Cwd: dst.dir}, h.env())
	if !d.Deny || !strings.Contains(d.Message, "has not passed the judge") {
		t.Fatalf("a port of an unmerged, unjudged change is refused: %+v", d)
	}
	runGit(t, src.dir, "update-ref", "refs/remotes/origin/main", head)
	if d := Hook(Input{Command: "git push", Cwd: dst.dir}, h.env()); !d.Deny || !strings.Contains(d.Message, "has not passed the judge") {
		t.Fatalf("a source's local origin/main, which anyone can set, proves nothing: %+v", d)
	}
	if err := NewStore(h.s.StateDir).RememberJudged(src.dir, "feat", head, nil); err != nil {
		t.Fatal(err)
	}
	if d := Hook(Input{Command: "git push", Cwd: dst.dir}, h.env()); d.Deny || len(h.started) != 0 {
		t.Errorf("an identical port of a change the judge passed runs with no judge: %+v", d)
	}

	extra := newRepo(t)
	extra.commit("port\n\nPort-of: "+src.dir+" "+base[:12]+".."+head[:12], map[string]string{"a.go": "package a\n\nvar X = 1\n", "b.go": "package a\n"})
	d = Hook(Input{Command: "git push", Cwd: extra.dir}, h.env())
	if !strings.Contains(d.Message, "started checking") {
		t.Fatalf("a port with an extra file judges it: %+v", d)
	}
	j := h.job(t)
	if len(j.Parent.Files) != 1 || j.Parent.Files[0].Path != "b.go" || j.Parent.Ported == nil || j.Parent.Ported.Files[0] != "a.go" {
		t.Errorf("only the extra file is judged, the rest named as a verified port: %+v %+v", j.Parent.Files, j.Parent.Ported)
	}

	two := newRepo(t)
	two.commit("x\n\nPort-of: a 1234567..1234567\nPort-of: b 1234567..1234567", map[string]string{"a.go": "package a\n"})
	if d := Hook(Input{Command: "git push", Cwd: two.dir}, h.env()); !strings.Contains(d.Message, "more than one Port-of") {
		t.Errorf("two trailers: %+v", d)
	}
	bad := newRepo(t)
	bad.commit("x\n\nPort-of: nonsense", map[string]string{"a.go": "package a\n"})
	if d := Hook(Input{Command: "git push", Cwd: bad.dir}, h.env()); !strings.Contains(d.Message, "is not `Port-of:") {
		t.Errorf("a malformed trailer: %+v", d)
	}
	missing := newRepo(t)
	missing.commit("x\n\nPort-of: "+filepath.Join(t.TempDir(), "gone")+" 1234567..1234567", map[string]string{"a.go": "package a\n"})
	if d := Hook(Input{Command: "git push", Cwd: missing.dir}, h.env()); !strings.Contains(d.Message, "does not exist here") {
		t.Errorf("a missing source: %+v", d)
	}
}

func TestHookNoDefaultBranch(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "feat")
	r := &repo{t: t, dir: runGit(t, dir, "rev-parse", "--show-toplevel")}
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	if d := h.push(r, "s"); !strings.Contains(d.Message, "git fetch origin first") {
		t.Errorf("no default branch to compare to: %+v", d)
	}
}

func TestHookUpToDate(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	runGit(t, r.dir, "update-ref", "refs/remotes/origin/feat", "HEAD")
	h := &hookEnv{s: testSettings(t)}
	if d := h.push(r, "s"); d.Deny {
		t.Error("a branch whose remote has its HEAD runs")
	}
}

func TestDryRun(t *testing.T) {
	r := newRepo(t)
	base := runGit(t, r.dir, "rev-parse", "HEAD")
	head := r.commit("code", map[string]string{"a.go": "package a\n", "x.txt": "x\n"})
	s := testSettings(t)
	rep, err := DryRun(r.dir, base, head, loader(s))
	if err != nil {
		t.Fatal(err)
	}
	if rep.Checkers != 1 || rep.Naive != 2 || len(rep.Files) != 1 || rep.Refused {
		t.Errorf("report = %+v", rep)
	}
	if _, err := DryRun(t.TempDir(), base, head, loader(s)); err == nil {
		t.Error("outside a repository is an error")
	}
	s.SkillMap = nil
	if _, err := DryRun(r.dir, base, head, func(string) (Settings, []engine.MatchedRule, error) { return s, nil, nil }); err == nil {
		t.Error("no skill map is an error")
	}
}

func TestDryRunRootOnly(t *testing.T) {
	r := newRepo(t)
	base := runGit(t, r.dir, "rev-parse", "HEAD")
	head := r.commit("code", map[string]string{"AGENTS.md": "agent rules", "a.go": "package a\n", "go.sum": "x\n"})
	s := testSettings(t)
	s.SkillMap = nil
	rep, err := DryRun(r.dir, base, head, loader(s))
	if err != nil {
		t.Fatalf("a repository with instruction files and no skill map: %v", err)
	}
	if !rep.RootOnly || rep.Checkers != 0 || rep.Refused {
		t.Errorf("got report %+v, want a root-only plan with no checkers", rep)
	}
	if !reflect.DeepEqual(rep.Files, []string{"AGENTS.md", "a.go"}) || !reflect.DeepEqual(rep.Skipped, []string{"go.sum"}) {
		t.Errorf("got files %v skipped %v, want AGENTS.md and a.go judged, go.sum skipped", rep.Files, rep.Skipped)
	}
	if rep.EstUSD <= 0 {
		t.Errorf("got estimate %v, want the parent session's", rep.EstUSD)
	}
}

func TestHookSkippedRepoAllowsPush(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.Skipped = true
	if d := h.push(r, "s"); d.Deny || len(h.started) > 0 {
		t.Errorf("got %+v with %d runs, want an allow and none", d, len(h.started))
	}
}

func TestRunRecordsTheProjectOfItsPush(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n\nfunc A() error { return nil }\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.Project = "acme/widgets"
	h.s.ContextPicks = []string{"docs/gone.md"}
	h.push(r, "s1")
	j := h.job(t)
	st := NewStore(h.s.StateDir)
	RunJob(context.Background(), j, &fakeRunner{answer: func(SessionRequest) SessionResult {
		return SessionResult{Text: `{"verdict":"pass","violations":[]}`}
	}}, st)

	meta, _, err := ReadRun(filepath.Join(h.s.StateDir, "runs"), j.RunID)
	if err != nil {
		t.Fatalf("reading run: %v", err)
	}
	if meta.Project != "acme/widgets" {
		t.Errorf("got run project %q, want acme/widgets", meta.Project)
	}
	if !reflect.DeepEqual(meta.ContextMissing, []string{"docs/gone.md"}) {
		t.Errorf("got run context missing %v, want [docs/gone.md]", meta.ContextMissing)
	}
	if meta.CheckerModel != "claude-sonnet-5-5" || meta.ParentModel != "claude-opus-5-5" || meta.CheckerEffort != "low" || meta.ParentEffort != "high" {
		t.Errorf("got checker %q %q and parent %q %q, want claude-sonnet-5-5 low and claude-opus-5-5 high", meta.CheckerModel, meta.CheckerEffort, meta.ParentModel, meta.ParentEffort)
	}
}

// numberedLine matches a diff line the judge numbered with its line in the
// new file: "<n> | <+ or space><code>".
var numberedLine = regexp.MustCompile(`^\s*(\d+) \| [+ ](.*)$`)

func TestHookNumbersDiffLinesByTheNewFile(t *testing.T) {
	r := newRepo(t)
	base := "package a\n\nimport \"os\"\n\nfunc A() {\n\tx := 1\n\t_ = x\n}\n\nfunc B() {\n\ty := 2\n\t_ = y\n}\n"
	r.commit("base", map[string]string{"a.go": base})
	runGit(t, r.dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	changed := strings.Replace(base, "\tx := 1\n", "\tdata, _ := os.ReadFile(\"p\")\n\t_ = data\n", 1)
	changed = strings.Replace(changed, "\ty := 2\n", "\ty := 3\n", 1)
	r.commit("code", map[string]string{"a.go": changed})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s1")
	j := h.job(t)

	fileLines := strings.Split(changed, "\n")
	for _, patch := range []string{j.Checkers[0].DiffFile, j.Parent.DiffFile} {
		data, err := os.ReadFile(patch)
		if err != nil {
			t.Fatal(err)
		}
		numbered := 0
		for _, line := range strings.Split(string(data), "\n") {
			m := numberedLine.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			numbered++
			n, _ := strconv.Atoi(m[1])
			if n < 1 || n > len(fileLines) || fileLines[n-1] != m[2] {
				t.Errorf("%s: line %q is numbered %d, but a.go:%d is not that code", filepath.Base(patch), m[2], n, n)
			}
		}
		if !strings.Contains(string(data), "data, _ := os.ReadFile") || numbered == 0 {
			t.Errorf("%s has no numbered new-file lines:\n%s", filepath.Base(patch), data)
		}
	}
}

func TestHookGivesTheParentTheContextAndRecordsMissingPicks(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"CLAUDE.md": "claude rules", "docs/style.md": "style rules", "a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.ContextPicks = []string{"docs/style.md", "docs/gone.md"}
	h.push(r, "s")
	j := h.job(t)
	want := []ContextFile{{Path: "CLAUDE.md", Text: "claude rules"}, {Path: "docs/style.md", Text: "style rules"}}
	if !reflect.DeepEqual(j.Parent.Context, want) {
		t.Errorf("got parent context %+v, want %+v", j.Parent.Context, want)
	}
	if !reflect.DeepEqual(j.ContextMissing, []string{"docs/gone.md"}) {
		t.Errorf("got missing %v, want [docs/gone.md]", j.ContextMissing)
	}
}

func TestHookDeniesContextOverTheCap(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"AGENTS.md": strings.Repeat("a", MaxContextBytes+1), "a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	d := h.push(r, "s")
	if !d.Deny || !strings.Contains(d.Message, "AGENTS.md") || len(h.started) != 0 {
		t.Errorf("got %+v (started %d), want a refusal naming AGENTS.md and no job", d, len(h.started))
	}
}

func TestHookRejudgesWhenOnlyTheContextChanged(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"CLAUDE.md": "claude rules v1", "a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.push(r, "s")
	h.answer(t, `{"verdict":"pass","violations":[]}`)
	err := os.WriteFile(filepath.Join(r.dir, "CLAUDE.md"), []byte("claude rules v2"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	d := h.push(r, "s")
	if !d.Deny || !strings.Contains(d.Message, "started checking") || len(h.started) != 2 {
		t.Fatalf("got %+v (started %d), want a new judging, not the cached pass", d, len(h.started))
	}
	if got := h.job(t).Parent.Context; len(got) != 1 || got[0].Text != "claude rules v2" {
		t.Errorf("got parent context %+v, want the changed CLAUDE.md", got)
	}
}

func TestPreNoMappingWithContextStartsRootOnly(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"AGENTS.md": "agent rules", "a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.SkillMap = nil
	d := h.push(r, "s")
	if !d.Deny || !strings.Contains(d.Message, "root judge only: no files are mapped to skills") || len(h.started) != 1 {
		t.Fatalf("got %+v (started %d), want a root-only judging started", d, len(h.started))
	}
	j := h.job(t)
	if !j.RootOnly || len(j.Checkers) != 0 {
		t.Errorf("got root_only %v with %d checkers, want a root-only job with none", j.RootOnly, len(j.Checkers))
	}
	if got := filePaths(j.Parent.Files); !reflect.DeepEqual(got, []string{"AGENTS.md", "a.go"}) {
		t.Errorf("got parent files %v, want every changed file", got)
	}
	if len(j.Parent.Context) != 1 || j.Parent.Context[0].Text != "agent rules" {
		t.Errorf("got parent context %+v, want AGENTS.md", j.Parent.Context)
	}
	if j.EstUSD != j.ParentUSD {
		t.Errorf("got estimate $%g, want one parent session ($%g)", j.EstUSD, j.ParentUSD)
	}
}

func TestPreNoMappingNoContextAllows(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.SkillMap = nil
	if d := h.push(r, "s"); d.Deny || len(h.started) != 0 {
		t.Errorf("got %+v (started %d), want the push allowed unjudged", d, len(h.started))
	}
}

func TestPreWithMappingStillRunsCheckers(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{"AGENTS.md": "agent rules", "a.go": "package a\n"})
	h := &hookEnv{s: testSettings(t)}
	d := h.push(r, "s")
	if !d.Deny || strings.Contains(d.Message, "root judge only") || len(h.started) != 1 {
		t.Fatalf("got %+v (started %d), want checkers started", d, len(h.started))
	}
	j := h.job(t)
	if j.RootOnly || len(j.Checkers) == 0 {
		t.Errorf("got root_only %v with %d checkers, want checkers", j.RootOnly, len(j.Checkers))
	}
	if len(j.Parent.Context) != 1 || j.Parent.Context[0].Text != "agent rules" {
		t.Errorf("got parent context %+v, want AGENTS.md", j.Parent.Context)
	}
}

func TestRootOnlySkipsLockAndGeneratedFiles(t *testing.T) {
	r := newRepo(t)
	r.commit("code", map[string]string{
		"AGENTS.md":         "agent rules",
		"package-lock.json": strings.Repeat("{}\n", DefaultMaxDiffBytes/3+1),
		".gitattributes":    "gen/*.go linguist-generated\n",
		"gen/api.go":        "package gen\n",
		"vendor/x/x.go":     "package x\n",
		"a.go":              "package a\n",
	})
	h := &hookEnv{s: testSettings(t)}
	h.s.SkillMap = nil
	d := h.push(r, "s")
	if !d.Deny || !strings.Contains(d.Message, "root judge only") || len(h.started) != 1 {
		t.Fatalf("got %+v (started %d), want a root-only judging started", d, len(h.started))
	}
	if !strings.Contains(d.Message, "package-lock.json") {
		t.Errorf("got start message %q, want it to name the skipped lockfile", d.Message)
	}
	j := h.job(t)
	got := filePaths(j.Parent.Files)
	want := []string{".gitattributes", "AGENTS.md", "a.go"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got judged files %v, want %v", got, want)
	}
	wantSkipped := []string{"gen/api.go", "package-lock.json", "vendor/x/x.go"}
	if !reflect.DeepEqual(j.SkippedFiles, wantSkipped) {
		t.Errorf("got skipped %v, want %v", j.SkippedFiles, wantSkipped)
	}
}

func TestRootOnlyAllowsAPushOfOnlySkippedFiles(t *testing.T) {
	r := newRepo(t)
	r.commit("rules", map[string]string{"AGENTS.md": "agent rules"})
	runGit(t, r.dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	r.commit("deps", map[string]string{"go.sum": "x v1 h1:abc\n"})
	h := &hookEnv{s: testSettings(t)}
	h.s.SkillMap = nil
	d := h.push(r, "s")
	if d.Deny || len(h.started) != 0 {
		t.Errorf("got %+v (started %d), want a lockfile-only push allowed", d, len(h.started))
	}
}
