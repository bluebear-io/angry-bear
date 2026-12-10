package judge

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const reviewDiff = `diff --git a/config.go b/config.go
new file mode 100644
--- /dev/null
+++ b/config.go
@@ -0,0 +1,4 @@
+package main
+func Load(path string) Config {
+	data, _ := os.ReadFile(path)
+}
diff --git a/util.go b/util.go
new file mode 100644
--- /dev/null
+++ b/util.go
@@ -0,0 +1,1 @@
+package main
`

const (
	ruleIgnored = "Never ignore a returned error: assign it and handle it."
	ruleWrap    = "Wrap every returned error with context."
)

// writeReviewRun records a run of one errors checker over config.go and
// util.go, its numbered patch kept in the run dir.
func writeReviewRun(t *testing.T, events ...RunEvent) (string, RunMeta) {
	t.Helper()
	dir := t.TempDir()
	patch := filepath.Join(t.TempDir(), "change-k-0.patch")
	if err := os.WriteFile(patch, []byte(NumberedDiff(reviewDiff)), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := RunMeta{ID: "r", Started: time.Now(), Checkers: []Checker{{
		Skill: "errors", Aspect: Aspect{Name: "errors", Text: ruleIgnored + "\n" + ruleWrap},
		Files: []File{{Path: "config.go"}, {Path: "util.go"}}, DiffFile: patch,
	}}}
	rec := NewRecorder(dir, meta, NewStore(t.TempDir()))
	for _, e := range events {
		rec.Emit(e)
	}
	meta, _, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	return dir, meta
}

func checkerIndex(i int) *int { return &i }

func fileOf(t *testing.T, r CheckerReview, path string) ReviewFile {
	t.Helper()
	for _, f := range r.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("no file %s in %+v", path, r.Files)
	return ReviewFile{}
}

func TestReviewJoinsVerdictViolationsToDiffLines(t *testing.T) {
	verdict := &Verdict{Verdict: "fail", Violations: []Violation{
		{File: "config.go", Line: 3, Skill: "errors", Rule: ruleIgnored, Why: "dropped", Evidence: "data, _ :=", Severity: SeverityBlock},
		{File: "config.go", Line: 40, Skill: "errors", Rule: ruleWrap, Why: "no wrap", Evidence: "Load", Severity: SeverityBlock},
		{File: "config.go", Skill: "other-skill", Rule: "not this checker's", Why: "x", Evidence: "y"},
	}}
	dir, meta := writeReviewRun(t,
		// The verdict wins over the checker's own finding lines.
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "util.go", Line: 1, Severity: SeverityBlock, Summary: "dropped by the parent"},
		RunEvent{Type: EventVerdict, Verdict: verdict},
	)
	_, evs, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewChecker(dir, meta, evs, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.DiffKept || r.Rule != ruleIgnored+"\n"+ruleWrap || r.Skill != "errors" {
		t.Errorf("review header: %+v", r)
	}
	cfg := fileOf(t, r, "config.go")
	if cfg.Status != FileFail || cfg.Findings != 2 {
		t.Errorf("config.go status %s with %d findings, want fail with 2", cfg.Status, cfg.Findings)
	}
	if len(cfg.Rules) != 2 || cfg.Rules[0] != ruleIgnored || cfg.Rules[1] != ruleWrap {
		t.Errorf("config.go violates %v", cfg.Rules)
	}
	line3 := cfg.Hunks[0].Lines[2]
	if line3.New != 3 || len(line3.Comments) != 1 || line3.Comments[0].Why != "dropped" || !line3.Comments[0].Blocks {
		t.Errorf("the finding on line 3 sits under line 3: %+v", line3)
	}
	if len(cfg.Comments) != 1 || cfg.Comments[0].Line != 40 {
		t.Errorf("a finding outside the diff is a file comment: %+v", cfg.Comments)
	}
	util := fileOf(t, r, "util.go")
	if util.Status != FilePass || util.Findings != 0 || len(util.Hunks) != 1 {
		t.Errorf("util.go passes with its diff: %+v", util)
	}
}

func TestReviewFallsBackToFindingEvents(t *testing.T) {
	dir, meta := writeReviewRun(t,
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "util.go", Line: 1, Severity: SeverityWarn, Summary: "package comment missing"},
	)
	_, evs, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewChecker(dir, meta, evs, 0)
	if err != nil {
		t.Fatal(err)
	}
	util := fileOf(t, r, "util.go")
	if util.Status != FileWarn || len(util.Rules) != 1 || util.Rules[0] != "package comment missing" {
		t.Errorf("a warning finding makes the file warn: %+v", util)
	}
	if got := util.Hunks[0].Lines[0].Comments; len(got) != 1 || got[0].Blocks {
		t.Errorf("the warning sits under line 1: %+v", got)
	}
	if fileOf(t, r, "config.go").Status != FilePass {
		t.Error("config.go has no findings")
	}
}

func TestReviewOfARunWithoutItsPatch(t *testing.T) {
	dir, meta := writeReviewRun(t,
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "config.go", Line: 3, Severity: SeverityBlock, Summary: "error dropped"},
	)
	// Runs recorded before the judge kept patches name none.
	meta.Checkers[0].Patch = ""
	_, evs, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewChecker(dir, meta, evs, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg := fileOf(t, r, "config.go")
	if r.DiffKept || len(cfg.Hunks) != 0 || len(cfg.Comments) != 1 || cfg.Status != FileFail {
		t.Errorf("without the patch, findings are file comments: %+v", r)
	}
}

func TestReviewRejectsAPatchOutsideTheRun(t *testing.T) {
	dir, meta := writeReviewRun(t)
	meta.Checkers[0].Patch = "../../etc/passwd"
	if _, err := ReviewChecker(dir, meta, nil, 0); err == nil {
		t.Error("a patch path outside the run dir is refused")
	}
}

func TestRunJobKeepsCheckerPatches(t *testing.T) {
	j, st := newJob(t, 2)
	for i := range j.Checkers {
		f := filepath.Join(st.Dir, "change-k-"+string(rune('0'+i))+".patch")
		if err := os.WriteFile(f, []byte("patch "+string(rune('0'+i))), 0o644); err != nil {
			t.Fatal(err)
		}
		j.Checkers[i].DiffFile = f
	}
	RunJob(context.Background(), j, &fakeRunner{answer: func(SessionRequest) SessionResult {
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}, st)
	// The state dir's patches are reused by the next push.
	for _, c := range j.Checkers {
		if err := os.Remove(c.DiffFile); err != nil {
			t.Fatal(err)
		}
	}
	runs := filepath.Join(st.Dir, "runs")
	data, err := os.ReadFile(filepath.Join(runs, j.RunID, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta RunMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatal(err)
	}
	for i, c := range meta.Checkers {
		got, err := os.ReadFile(filepath.Join(runs, j.RunID, c.Patch))
		if err != nil || string(got) != "patch "+string(rune('0'+i)) {
			t.Errorf("checker %d keeps its patch as %q: %q %v", i, c.Patch, got, err)
		}
	}
	if j.Checkers[0].Patch != "" {
		t.Error("recording leaves the job's checkers alone")
	}
}

// The real run's case: the errors checker warned on a test file the parent
// judge left out of its verdict, which keeps only config.go.
func TestReviewShowsFindingsTheParentDropped(t *testing.T) {
	verdict := &Verdict{Verdict: "fail", Violations: []Violation{
		{File: "config.go", Line: 3, Skill: "errors", Rule: ruleIgnored, Why: "dropped", Evidence: "data, _ :=", Severity: SeverityBlock},
	}}
	dir, meta := writeReviewRun(t,
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "config.go", Line: 3, Severity: SeverityBlock, Summary: "ReadFile error discarded"},
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "util.go", Line: 1, Severity: SeverityWarn, Summary: "result never checked"},
		RunEvent{Type: EventVerdict, Verdict: verdict},
	)
	_, evs, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewChecker(dir, meta, evs, 0)
	if err != nil {
		t.Fatal(err)
	}
	util := fileOf(t, r, "util.go")
	if util.Status != FilePass || util.Findings != 0 || util.Dropped != 1 || len(util.Rules) != 0 {
		t.Errorf("a finding the parent dropped leaves the file passed, counted as dropped: %+v", util)
	}
	if got := util.Hunks[0].Lines[0].Comments; len(got) != 1 || !got[0].Dropped || got[0].Rule != "result never checked" {
		t.Errorf("the dropped finding still sits under its line: %+v", got)
	}
	cfg := fileOf(t, r, "config.go")
	if cfg.Dropped != 0 || cfg.Findings != 1 || len(cfg.Hunks[0].Lines[2].Comments) != 1 {
		t.Errorf("a finding the verdict kept shows once, as the verdict's: %+v", cfg)
	}
}

// writeTwoAspectRun records a run whose errors skill has two aspect
// checkers over the same files, as an unmerged split plans them.
func writeTwoAspectRun(t *testing.T, events ...RunEvent) (string, RunMeta) {
	t.Helper()
	dir := t.TempDir()
	patch := filepath.Join(t.TempDir(), "change-k-0.patch")
	if err := os.WriteFile(patch, []byte(NumberedDiff(reviewDiff)), 0o644); err != nil {
		t.Fatal(err)
	}
	files := []File{{Path: "config.go"}, {Path: "util.go"}}
	meta := RunMeta{ID: "r", Top: "/work/repo", Started: time.Now(), Checkers: []Checker{
		{Skill: "errors", Aspect: Aspect{Name: "errors: ignored", Text: ruleIgnored}, Files: files, DiffFile: patch},
		{Skill: "errors", Aspect: Aspect{Name: "errors: wrap", Text: ruleWrap}, Files: files, DiffFile: patch},
	}}
	rec := NewRecorder(dir, meta, NewStore(t.TempDir()))
	for _, e := range events {
		rec.Emit(e)
	}
	meta, _, err := ReadRun(dir, "r")
	if err != nil {
		t.Fatal(err)
	}
	return dir, meta
}

func reviewOf(t *testing.T, dir string, meta RunMeta, n int) CheckerReview {
	t.Helper()
	_, evs, err := ReadRun(dir, meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReviewChecker(dir, meta, evs, n)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestReviewGivesAParentViolationOnlyToTheAspectThatFoundIt(t *testing.T) {
	// The parent's verdict names no aspect: the ignored-errors aspect found
	// line 3, and the wrap rule's text is the wrap aspect's.
	verdict := &Verdict{Verdict: "fail", Violations: []Violation{
		{File: "config.go", Line: 3, Skill: "errors", Rule: "errors must be handled", Why: "dropped", Evidence: "data, _ :=", Severity: SeverityBlock},
		{File: "util.go", Line: 1, Skill: "errors", Rule: ruleWrap, Why: "no wrap", Evidence: "Load", Severity: SeverityBlock},
	}}
	dir, meta := writeTwoAspectRun(t,
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "config.go", Line: 3, Severity: SeverityBlock, Summary: "ReadFile error discarded"},
		RunEvent{Type: EventVerdict, Verdict: verdict},
	)
	ignored, wrap := reviewOf(t, dir, meta, 0), reviewOf(t, dir, meta, 1)
	if f := fileOf(t, ignored, "config.go"); f.Status != FileFail || f.Findings != 1 || f.Dropped != 0 {
		t.Errorf("the aspect that found config.go:3 keeps it: %+v", f)
	}
	if f := fileOf(t, wrap, "config.go"); f.Status != FilePass || f.Findings != 0 {
		t.Errorf("the other aspect never reported config.go:3: %+v", f)
	}
	if f := fileOf(t, wrap, "util.go"); f.Status != FileFail || f.Findings != 1 {
		t.Errorf("a violation no checker found goes to the aspect whose text holds its rule: %+v", f)
	}
	if f := fileOf(t, ignored, "util.go"); f.Status != FilePass {
		t.Errorf("the ignored-errors aspect has no util.go violation: %+v", f)
	}
}

func TestReviewNormalizesPathsTheModelsWrite(t *testing.T) {
	verdict := &Verdict{Verdict: "fail", Violations: []Violation{
		{File: "/work/repo/config.go", Line: 3, Skill: "errors", Rule: ruleIgnored, Why: "dropped", Evidence: "data, _ :=", Severity: SeverityBlock},
		{File: "b/util.go", Line: 1, Skill: "errors", Rule: ruleWrap, Why: "no wrap", Evidence: "Load", Severity: SeverityBlock},
	}}
	dir, meta := writeReviewRun(t,
		RunEvent{Type: EventFinding, CheckerIndex: checkerIndex(0), File: "./config.go", Line: 3, Severity: SeverityBlock, Summary: "ReadFile error discarded"},
		RunEvent{Type: EventVerdict, Verdict: verdict},
	)
	meta.Top = "/work/repo"
	r := reviewOf(t, dir, meta, 0)
	if len(r.Files) != 2 {
		t.Fatalf("every path names one of the checker's two files: %+v", r.Files)
	}
	cfg := fileOf(t, r, "config.go")
	if cfg.Findings != 1 || cfg.Dropped != 0 || len(cfg.Hunks[0].Lines[2].Comments) != 1 {
		t.Errorf("an absolute violation path and a ./ finding path meet under line 3: %+v", cfg)
	}
	if util := fileOf(t, r, "util.go"); util.Status != FileFail || len(util.Hunks[0].Lines[0].Comments) != 1 {
		t.Errorf("a b/ violation path sits under util.go line 1: %+v", util)
	}
}

func TestNormalizePathKeepsRealDirectoriesNamedLikeDiffPrefixes(t *testing.T) {
	known := []string{"a/after.go", "util.go"}
	cases := map[string]string{
		"a/after.go":         "a/after.go",
		"b/a/after.go":       "a/after.go",
		"./util.go":          "util.go",
		"/work/repo/util.go": "util.go",
		"/elsewhere/util.go": "/elsewhere/util.go",
		"b/unknown.go":       "b/unknown.go",
	}
	for in, want := range cases {
		if got := normalizePath("/work/repo", in, known); got != want {
			t.Errorf("normalizePath(%q) = %q, want %q", in, got, want)
		}
	}
}
