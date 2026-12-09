package judge

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

func TestIsPush(t *testing.T) {
	tests := []struct {
		cmd  string
		want bool
	}{
		{"git push", true},
		{"git push -u origin feat", true},
		{"git -C /x push", true},
		{"git -c a=b --no-pager push --force-with-lease", true},
		{"cd x && git push", true},
		{"git stash push", false},
		{"git push --delete origin x", false},
		{"git push -d origin x", false},
		{"git push --tags", false},
		{"git push origin --tags", false},
		{"git push origin feat --tags", true},
		{"/usr/bin/git push origin feat", true},
		{`"C:/Program Files/Git/cmd/git.exe" push`, true},
		{"git push -o ci.skip origin feat", true},
		{"git commit -m push", false},
		{"echo hi", false},
	}
	for _, tt := range tests {
		if got := IsPush(tt.cmd); got != tt.want {
			t.Errorf("IsPush(%q) = %v, want %v", tt.cmd, got, tt.want)
		}
	}
}

func TestIsOverride(t *testing.T) {
	tests := []struct {
		cmd  string
		want bool
	}{
		{"git push -o angry-bear-override", true},
		{"git push -oangry-bear-override origin feat", true},
		{"git push --push-option=angry-bear-override origin feat", true},
		{"git push --push-option angry-bear-override origin feat", true},
		{"git push -u -o ci.skip origin feat -o angry-bear-override --force-with-lease", true},
		{"git push origin feat -o 'angry-bear-override'", true},
		{"git push -o ci.skip origin feat", false},
		{"git push origin angry-bear-override", false},
		{"git push origin feat/angry-bear-override", false},
		{"git push -o angry-bear-override-later origin feat", false},
		{"git push --push-option=xangry-bear-override origin feat", false},
		{`git commit -m "-o angry-bear-override" && git push origin feat`, false},
		{"git stash push -o angry-bear-override", false},
		{`git commit -m "use git push -o 'angry-bear-override' to skip" && git push origin feat`, false},
		{`git commit -m "x; git push -o angry-bear-override " && git push`, false},
		{"git push -o angry-bear-override origin a && git push origin b", false},
		{"git push -o angry-bear-override origin a; git push -o angry-bear-override origin b", true},
		{`git commit -m "fix; done" && git push -o angry-bear-override`, true},
		{"echo `git push origin b` && git push -o angry-bear-override", false},
		{`echo "$(git push origin b)" && git push -o angry-bear-override`, false},
		{"git push -o angry-bear-override && bash -c 'git push origin b'", false},
		{`git push -o angry-bear-override && sh -c "git push origin b"`, false},
		{"echo hi", false},
	}
	for _, tt := range tests {
		got := IsOverride(tt.cmd)
		if got != tt.want {
			t.Errorf("IsOverride(%q) = %v, want %v", tt.cmd, got, tt.want)
		}
	}
}

func TestPushTarget(t *testing.T) {
	for _, ok := range []string{"git push", "git push origin", "git push -u origin feat", "git push origin HEAD", "git push origin +feat", "git push origin HEAD:refs/heads/feat"} {
		if why := PushTarget(ok, "feat"); why != "" {
			t.Errorf("PushTarget(%q) refused: %s", ok, why)
		}
	}
	for _, ok := range []string{"git push -o ci.skip origin feat", "git push --push-option ci.skip origin feat", "git push --repo origin feat",
		"git push --receive-pack /x/git-receive-pack origin feat", "git push --exec /x/rp origin", "git push origin feat --tags"} {
		if why := PushTarget(ok, "feat"); why != "" {
			t.Errorf("PushTarget(%q) refused: an option's value is no remote or branch: %s", ok, why)
		}
	}
	for _, all := range []string{"git push --all", "git push --all origin", "git push --mirror origin", "git push --branches origin"} {
		if why := PushTarget(all, "feat"); !strings.Contains(why, "every branch") {
			t.Errorf("PushTarget(%q) does not refuse a push of every branch: %q", all, why)
		}
	}
	if why := PushTarget("git push --repo origin main", "feat"); !strings.Contains(why, "names main") {
		t.Errorf("with --repo every word is a branch: %q", why)
	}
	why := PushTarget("git push origin main", "feat")
	if !strings.Contains(why, "names main") || !strings.Contains(why, "(feat)") {
		t.Errorf("refusal does not name the branches: %s", why)
	}
	if PushTarget("echo", "feat") != "" {
		t.Error("a non-push is not refused")
	}
}

func TestCommandDir(t *testing.T) {
	cwd := t.TempDir()
	abs := t.TempDir()
	tests := map[string]string{
		"git push":                               cwd,
		`git -C "` + abs + `" push`:              abs,
		"cd sub && git push":                     filepath.Join(cwd, "sub"),
		"cd '" + abs + "' && git push --dry-run": abs,
	}
	for cmd, want := range tests {
		if got := CommandDir(cmd, cwd); got != want {
			t.Errorf("CommandDir(%q) = %q, want %q", cmd, got, want)
		}
	}
}

const twoFileDiff = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1,2 @@\n-old  \n+new\n+more\ndiff --git a/b.bin b/b.bin\nBinary files differ\n"

func TestJobTimeout(t *testing.T) {
	tests := []struct {
		checkers, concurrency int
		want                  time.Duration
	}{
		{12, 6, 3 * 15 * time.Minute},
		{13, 6, 4 * 15 * time.Minute},
		{1, 6, 2 * 15 * time.Minute},
		{12, 0, 3 * 15 * time.Minute},
	}
	for _, tt := range tests {
		if got := JobTimeout(tt.checkers, tt.concurrency, 15*time.Minute); got != tt.want {
			t.Errorf("JobTimeout(%d, %d) = %v, want %v", tt.checkers, tt.concurrency, got, tt.want)
		}
	}
}

func TestLockToken(t *testing.T) {
	f := filepath.Join(t.TempDir(), "lock")
	tok, err := takeLock(f, time.Hour)
	if err != nil || tok == "" {
		t.Fatalf("takeLock: %q %v", tok, err)
	}
	if _, err := takeLock(f, time.Hour); err == nil {
		t.Error("a live lock is not taken twice")
	}
	old := time.Now().Add(-30 * time.Minute)
	if err := os.Chtimes(f, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := takeLock(f, time.Hour); err == nil {
		t.Error("a lock is alive until its own expiry, however old its file")
	}
	releaseLock(f, "someone-else")
	if _, err := os.Stat(f); err != nil {
		t.Error("another holder's token does not release the lock")
	}
	releaseLock(f, tok)
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Error("the holder's token releases the lock")
	}
	if _, err := takeLock(f, -time.Second); err != nil {
		t.Fatal(err)
	}
	if tok2, err := takeLock(f, time.Hour); err != nil || tok2 == "" {
		t.Errorf("an expired lock is taken over: %v", err)
	}
}

func TestDiffByFileAndChangedLines(t *testing.T) {
	parts := DiffByFile(twoFileDiff)
	if len(parts) != 2 {
		t.Fatalf("parts = %d, want 2", len(parts))
	}
	got, ok := ChangedLines(parts["a.go"])
	if !ok || !reflect.DeepEqual(got, []string{"-old", "+new", "+more"}) {
		t.Errorf("ChangedLines = %v %v", got, ok)
	}
	if _, ok := ChangedLines(parts["b.bin"]); ok {
		t.Error("a part with no hunk is not comparable")
	}
}

func TestGroupsOf(t *testing.T) {
	size := map[string]int{"a": 6, "b": 5, "c": 4, "d": 1}
	groups, tooBig := GroupsOf([]string{"a", "b", "c", "d"}, func(p string) int { return size[p] }, 10)
	if tooBig != "" {
		t.Fatalf("tooBig = %s", tooBig)
	}
	seen := 0
	for _, g := range groups {
		sum := 0
		for _, f := range g {
			sum += size[f]
			seen++
		}
		if sum > 10 {
			t.Errorf("group %v is %d, over the limit", g, sum)
		}
	}
	if seen != 4 {
		t.Errorf("files kept whole: %d of 4", seen)
	}
	if _, tooBig := GroupsOf([]string{"a"}, func(string) int { return 11 }, 10); tooBig != "a" {
		t.Errorf("a file over the limit is refused, got %q", tooBig)
	}
}

func TestAspectsOf(t *testing.T) {
	s := AspectsOf("go", goSkill+"\n```\n## not a heading\n```\n## Tests\nTable-driven tests.\n")
	if s.Principles != "## Principles\nKeep it simple." {
		t.Errorf("principles = %q", s.Principles)
	}
	var names []string
	for _, a := range s.Aspects {
		names = append(names, a.Name)
	}
	want := []string{"go: Wrap", "go: Never swallow", "go: Tests"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("aspects = %v, want %v", names, want)
	}
	one := AspectsOf("tiny", "---\nname: tiny\n---\nJust one rule.\n")
	if len(one.Aspects) != 1 || one.Aspects[0].Name != "tiny" || one.Aspects[0].Text != "Just one rule." {
		t.Errorf("a skill with no sections = %+v", one)
	}
}

func TestNamedAndSamplePaths(t *testing.T) {
	got := NamedPaths("Edit `web/src/a.tsx:12`, `services/**`, `make test`, `README.md` and `foo`.")
	want := []string{"web/src/a.tsx", "services/**", "README.md"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NamedPaths = %v, want %v", got, want)
	}
	if SamplePath("web/**/*.{ts,tsx}") != "web/x/x/x.ts" {
		t.Errorf("SamplePath = %s", SamplePath("web/**/*.{ts,tsx}"))
	}
}

func TestSkillMap(t *testing.T) {
	s := Settings{PlanPaths: []string{"docs/plans/*.md"}, PlanSkills: []string{"plans"}, IgnoreSkills: []string{"process"}}
	rules := []engine.MatchedRule{
		{Rule: engine.Rule{Tool: "Edit", Path: "web/**", Skill: "console"}},
		{Rule: engine.Rule{Tool: "Write", Path: "*.go", Skill: "go"}},
		{Rule: engine.Rule{Tool: "Bash", Command: "git *", Skill: "git"}},
		{Rule: engine.Rule{Tool: "Edit", Path: "**", Skill: "process"}},
	}
	m := NewSkillMap(s, rules)
	if m == nil {
		t.Fatal("no skill map")
	}
	if got := m.SkillsOf("web/a.tsx", ""); !reflect.DeepEqual(got, []string{"console"}) {
		t.Errorf("web file skills = %v", got)
	}
	if got := m.SkillsOf("cmd/x/main.go", ""); !reflect.DeepEqual(got, []string{"go"}) {
		t.Errorf("go file skills = %v (the ignored skill must not apply)", got)
	}
	if got := m.SkillsOf("docs/plans/p.md", "touches `web/src/a.tsx`"); !reflect.DeepEqual(got, []string{"console", "plans"}) {
		t.Errorf("a plan naming web gets console: %v", got)
	}
	if got := m.SkillsOf("docs/plans/p.md", "no paths"); !reflect.DeepEqual(got, []string{"plans"}) {
		t.Errorf("a plan naming nothing gets only the plan skills: %v", got)
	}
	if NewSkillMap(Settings{}, nil) != nil {
		t.Error("no rules and no plan skills is no skill map")
	}
	explicit := NewSkillMap(Settings{SkillMap: []engine.JudgeSkillPath{{Path: "lib/**", Skill: "lib"}}}, rules)
	if got := explicit.SkillsOf("web/a.tsx", ""); len(got) != 0 {
		t.Errorf("an explicit map replaces the rules: %v", got)
	}
}

func TestBuildCheckers(t *testing.T) {
	split := map[string]SkillSplit{
		"go":      AspectsOf("go", goSkill),
		"console": {Aspects: []Aspect{{Skill: "console", Name: "console", Text: "x"}}},
	}
	files := []File{{Path: "a.go", Skills: []string{"go"}}, {Path: "b.go", Skills: []string{"go"}}}
	in := CheckerInput{Groups: [][]File{files}, Split: split, IsPlan: func(string) bool { return false }, MergeUnder: 200}

	in.LinesOf = func(string) int { return 10 }
	small, naive := BuildCheckers(in)
	if len(small) != 1 || small[0].Aspect.Name != "go: all 2 aspects" || naive != 2 {
		t.Errorf("a small diff is one merged checker: %d %v naive %d", len(small), small, naive)
	}
	in.LinesOf = func(string) int { return 150 }
	big, _ := BuildCheckers(in)
	if len(big) != 2 {
		t.Errorf("a large diff is one checker per aspect: %d", len(big))
	}
	if len(big[0].Files) != 2 {
		t.Error("a checker holds only its skill's files")
	}
	in.Groups = [][]File{{{Path: "x.txt", Skills: nil}}}
	if none, _ := BuildCheckers(in); len(none) != 0 {
		t.Error("no checker starts for a file under no skill")
	}
	// a code skill counts only code lines: a long plan alone keeps it merged
	in.Groups = [][]File{{{Path: "plan.md", Skills: []string{"go"}}}}
	in.IsPlan = func(p string) bool { return p == "plan.md" }
	in.LinesOf = func(string) int { return 1000 }
	if merged, _ := BuildCheckers(in); len(merged) != 1 {
		t.Errorf("a plan's lines do not split a code skill: %d", len(merged))
	}
	in.PlanSkills = map[string]bool{"go": true}
	if split, _ := BuildCheckers(in); len(split) != 2 {
		t.Errorf("a plan skill counts the plan's lines: %d", len(split))
	}
}

func TestCheckerDiffAndBySkill(t *testing.T) {
	by := DiffByFile(twoFileDiff)
	d := CheckerDiff([]File{{Path: "a.go"}}, by)
	if !strings.Contains(d, "a.go") || strings.Contains(d, "b.bin") {
		t.Errorf("a checker's diff holds only its own files: %q", d)
	}
	n := CheckersBySkill([]Checker{{Skill: "go"}, {Skill: "go"}, {Skill: "web"}})
	if n["go"] != 2 || n["web"] != 1 {
		t.Errorf("by skill = %v", n)
	}
}

func TestEstimateAndBudget(t *testing.T) {
	c := Costs{Checker: 0.2, Parent: 0.4}
	checkers := []Checker{{Skill: "go", Aspect: Aspect{Name: "go: all 2 aspects"}}, {Skill: "go", Aspect: Aspect{Name: "go: Wrap"}}}
	if got := EstimateUSD(checkers, c); got < 0.899 || got > 0.901 {
		t.Errorf("estimate = %v, want 0.9 (merged at 1.5x)", got)
	}
	files := []File{{Path: "a.go", Skills: []string{"go"}}, {Path: "w.ts", Skills: []string{"web"}}}
	if BudgetRefusal(checkers, 0.9, files, 12, 4) != "" {
		t.Error("within the budget nothing is refused")
	}
	why := BudgetRefusal(checkers, 0.9, files, 1, 4)
	for _, want := range []string{"too big for one push", "2 checkers", "go ×2", "- go: a.go", "- web: w.ts", "Split the work"} {
		if !strings.Contains(why, want) {
			t.Errorf("refusal lacks %q:\n%s", want, why)
		}
	}
	if BudgetRefusal(checkers, 500, files, 12, math.Inf(1)) != "" {
		t.Error("with no cost cap (the default) a big push's cost is paid, not refused")
	}
	if strings.Contains(BudgetRefusal(checkers, 0.9, files, 1, math.Inf(1)), "$+Inf") {
		t.Error("no cost cap is not named as a limit")
	}
	if BudgetRefusal(checkers, 5, files, 12, 4) == "" {
		t.Error("over a configured money budget is refused")
	}
}

func TestAverageCosts(t *testing.T) {
	dir := t.TempDir()
	got, err := AverageCosts(filepath.Join(dir, "none"), "claude-opus-5-5", "medium", "claude-sonnet-5-5", "medium")
	if err != nil {
		t.Fatal(err)
	}
	if got.Checker <= got.Parent {
		t.Errorf("no log: each model's own built-in cost, Opus above Sonnet, got %+v", got)
	}
	log := filepath.Join(dir, "judge.log")
	body := `{"model":"claude-sonnet-5-5","effort":"medium","judge":"a","cost":0.1}
{"model":"claude-sonnet-5-5","effort":"medium","judge":"b","cost":0.3}
{"model":"claude-haiku-5-5","effort":"medium","judge":"c","cost":9}
{"model":"claude-sonnet-5-5","effort":"max","judge":"d","cost":9}
{"model":"claude-opus-5-5","effort":"medium","judge":"parent","cost":1}
{"model":"claude-sonnet-5-5","effort":"medium","judge":"parent","cost":9}
not json
{"planned":3}
`
	if err := os.WriteFile(log, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = AverageCosts(log, "claude-sonnet-5-5", "medium", "claude-opus-5-5", "medium")
	if err != nil {
		t.Fatal(err)
	}
	if got.Checker < 0.199 || got.Checker > 0.201 || got.Parent != 1 {
		t.Errorf("averages = %+v, want only the chosen model and effort's sessions", got)
	}
	if _, err := AverageCosts(log, "sonnet", "medium", "claude-opus-5-5", "medium"); err == nil {
		t.Error("a model outside the judge's list is rejected")
	}
}

func TestParseVerdict(t *testing.T) {
	if v := ParseVerdict("sure: " + passJSON + " done"); v == nil || v.Verdict != "pass" {
		t.Errorf("a verdict inside text is read: %+v", v)
	}
	for _, bad := range []string{"", "no json", `{"verdict":"maybe","violations":[]}`, `{"verdict":"pass"}`, `{bad`} {
		if ParseVerdict(bad) != nil {
			t.Errorf("ParseVerdict(%q) is not a verdict", bad)
		}
	}
}

func TestDecide(t *testing.T) {
	v := &Verdict{Verdict: "fail", Violations: []Violation{
		{File: "a", Severity: "block", Evidence: "x() returns nil on error"},
		{File: "b", Severity: "block"},
		{File: "c"},
		{File: "d", Evidence: "rule text"},
		{File: "e", Severity: "warn", Evidence: "e"},
		{File: "f", Severity: "ask", Question: "keep?"},
	}}
	blocks, warns := Decide(v)
	var b, w []string
	for _, x := range blocks {
		b = append(b, x.File)
	}
	for _, x := range warns {
		w = append(w, x.File)
	}
	if !reflect.DeepEqual(b, []string{"a", "d", "f"}) || !reflect.DeepEqual(w, []string{"b", "c", "e"}) {
		t.Errorf("blocks %v warns %v", b, w)
	}
	msg := RefusalMessage(blocks)
	for _, want := range []string{"ASK THE USER", "Ask the user: keep?", "FAIL", "Evidence: x() returns nil on error", "- a [", "- d ["} {
		if !strings.Contains(msg, want) {
			t.Errorf("refusal lacks %q:\n%s", want, msg)
		}
	}
	if !strings.Contains(RefusalMessage([]Violation{{File: "q", Line: 3, Severity: "ask"}}), "q:3") {
		t.Error("an ask with no question still names the place")
	}
	if !strings.Contains(WarningsText(warns), "did not block") {
		t.Error("warnings text")
	}
}

func TestVerdictKey(t *testing.T) {
	files := []File{{Path: "a.go", Skills: []string{"go"}}}
	k := VerdictKey("/r", "diff", files, []string{"skill v1"}, nil, nil)
	if len(k) != 32 || k != VerdictKey("/r", "diff", files, []string{"skill v1"}, nil, nil) {
		t.Errorf("the same input gives the same key: %s", k)
	}
	if k == VerdictKey("/r", "diff", files, []string{"skill v2"}, nil, nil) {
		t.Error("another skill text gives another key")
	}
	if k == VerdictKey("/r", "diff", files, []string{"skill v1"}, nil, []Violation{{File: "a.go"}}) {
		t.Error("earlier violations give another key")
	}
}

func TestResolveDefaults(t *testing.T) {
	home, top, abs := t.TempDir(), t.TempDir(), t.TempDir()
	s, err := Resolve(nil, home, top, []string{".claude/skills", abs})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if s.CheckerModel != "claude-opus-5-5" || s.ParentModel != "claude-opus-5-5" || s.CheckerEffort != "medium" || s.ParentEffort != "medium" {
		t.Errorf("got models %q/%q and efforts %q/%q, want claude-opus-5-5 and medium", s.CheckerModel, s.ParentModel, s.CheckerEffort, s.ParentEffort)
	}
	if s.Enabled || s.MaxCheckers != 12 || !math.IsInf(s.MaxUSD, 1) || s.MergeUnderLines != math.MaxInt || s.Concurrency != 6 {
		t.Errorf("defaults = %+v", s)
	}
	want := []string{filepath.Join(top, ".claude/skills"), abs, filepath.Join(home, ".claude", "skills")}
	if !reflect.DeepEqual(s.SkillDirs, want) {
		t.Errorf("skill dirs = %v, want %v", s.SkillDirs, want)
	}
	if s.StateDir != filepath.Join(home, ".angry-bear", "judge") || s.SeverityPolicy != DefaultSeverityPolicy {
		t.Errorf("state dir %s", s.StateDir)
	}
	on := true
	o, err := Resolve(&engine.JudgeConfig{Enabled: &on, MaxUSD: 1.5, CheckerModel: "claude-haiku-5-5", ParentEffort: "xhigh", SkillDirs: []string{abs}, RequirePlan: &on}, home, top, nil)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !o.Enabled || o.MaxUSD != 1.5 || o.CheckerModel != "claude-haiku-5-5" || o.ParentEffort != "xhigh" || o.CheckerEffort != "medium" || !reflect.DeepEqual(o.SkillDirs, []string{abs}) || !o.RequirePlan {
		t.Errorf("overrides = %+v", o)
	}
}

func TestResolveRejectsAModelOutsideTheList(t *testing.T) {
	for _, c := range []engine.JudgeConfig{{CheckerModel: "sonnet"}, {ParentModel: "claude-opus-4"}} {
		_, err := Resolve(&c, t.TempDir(), "", nil)
		if err == nil || !strings.Contains(err.Error(), "claude-opus-5-5, claude-sonnet-5-5, claude-haiku-5-5, claude-fable-5-2") {
			t.Errorf("Resolve(%+v) error = %v, want one naming the allowed models", c, err)
		}
	}
}

func TestResolveRejectsAnUnknownEffort(t *testing.T) {
	for _, c := range []engine.JudgeConfig{{CheckerEffort: "extreme"}, {ParentEffort: "Medium"}} {
		if _, err := Resolve(&c, t.TempDir(), "", nil); err == nil || !strings.Contains(err.Error(), "low, medium, high, xhigh, max") {
			t.Errorf("Resolve(%+v) error = %v, want one naming the allowed efforts", c, err)
		}
	}
}

func TestRenameProject(t *testing.T) {
	if got := RenameProject("oneshot-api /oneshot/ oneshotx", "oneshot", "skel"); got != "skel-api /skel/ oneshotx" {
		t.Errorf("RenameProject = %s", got)
	}
	if RenameProject("a", "", "b") != "a" {
		t.Error("no names: unchanged")
	}
}

func TestPlanChangedText(t *testing.T) {
	got := PlanChangedText("diff --git a/p.md b/p.md\n--- a/p.md\n+++ b/p.md\n@@ -1,2 +1,2 @@\n Keep `services/x/a.ts`.\n-Old `lib/y.ts`.\n+New `web/z.tsx`.\n")
	if got != "Old `lib/y.ts`.\nNew `web/z.tsx`." {
		t.Errorf("PlanChangedText = %q", got)
	}
	m := NewSkillMap(Settings{PlanPaths: []string{"docs/plans/*.md"}, PlanSkills: []string{"plans"}, SkillMap: []engine.JudgeSkillPath{{Path: "services/**", Skill: "api"}}}, nil)
	text := PlanChangedText("@@ -1 +1,2 @@\n Keep `services/x/a.ts`.\n+Only words.\n")
	if got := m.SkillsOf("docs/plans/p.md", text); !reflect.DeepEqual(got, []string{"plans"}) {
		t.Errorf("a plan's skills come from the lines a push changes, never the rest of the plan: %v", got)
	}
}

func TestOneReviewerPerStandard(t *testing.T) {
	split := map[string]SkillSplit{"go": AspectsOf("go", goSkill), "web": AspectsOf("web", goSkill)}
	files := []File{{Path: "a.go", Skills: []string{"go"}}, {Path: "w.ts", Skills: []string{"web"}}}
	in := CheckerInput{Groups: [][]File{files}, Split: split, IsPlan: func(string) bool { return false },
		MergeUnder: DefaultMergeUnderLines, LinesOf: func(string) int { return 100000 }}
	checkers, naive := BuildCheckers(in)
	if len(checkers) != 2 || naive != 4 {
		t.Fatalf("one reviewer per standard, however many lines its files change: %d (naive %d)", len(checkers), naive)
	}
	for _, c := range checkers {
		if c.Aspect.Name != c.Skill+": all 2 aspects" || len(c.Files) != 1 || c.Files[0].Skills[0] != c.Skill {
			t.Errorf("a reviewer holds all its aspects and only its standard's files: %+v", c)
		}
	}
	// a long plan gets one reviewer per standard too
	in.Groups = [][]File{{{Path: "plan.md", Skills: []string{"go", "web"}}}}
	in.IsPlan = func(string) bool { return true }
	in.PlanSkills = map[string]bool{"go": true, "web": true}
	if plan, _ := BuildCheckers(in); len(plan) != 2 {
		t.Errorf("a long plan: one reviewer per standard, got %d", len(plan))
	}
}

func TestParseFindingLine(t *testing.T) {
	tests := []struct {
		line string
		want Finding
		ok   bool
	}{
		{"FINDING: internal/a.go:42 high missing test for Parse", Finding{"internal/a.go", 42, "high", "missing test for Parse"}, true},
		{"FINDING: a.go high x", Finding{"a.go", 0, "high", "x"}, true},
		{"FINDING: a.go:1 high {\"verdict\":\"fail\"}", Finding{}, false},
		{"not a finding", Finding{}, false},
		{"FINDING: a.go", Finding{}, false},
	}
	for _, tt := range tests {
		got, ok := ParseFindingLine(tt.line)
		if ok != tt.ok || got != tt.want {
			t.Errorf("ParseFindingLine(%q) = %+v, %v; want %+v, %v", tt.line, got, ok, tt.want, tt.ok)
		}
	}
}

func TestVerdictIgnoresFindingLines(t *testing.T) {
	final := `{"verdict":"fail","violations":[{"file":"a.go","skill":"s","rule":"r","why":"w","evidence":"e"}]}`
	findings := "FINDING: a.go:1 high one\nFINDING: b.go:2 warn two\nFINDING: c.go high three\n"
	if !reflect.DeepEqual(ParseVerdict(final), ParseVerdict(findings+final)) {
		t.Fatalf("finding lines changed the verdict")
	}
	if ParseVerdict(findings+final) == nil {
		t.Fatal("verdict not parsed")
	}
}

func TestFindingWithoutJSONIsNoVerdict(t *testing.T) {
	if v := ParseVerdict("FINDING: a.go:1 high one\nFINDING: b.go:2 warn two\n"); v != nil {
		t.Fatalf("got %+v", v)
	}
}
