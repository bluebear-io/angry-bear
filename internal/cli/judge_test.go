// judge_test.go tests `angry-bear judge`: its switch, hook and run.
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bluebear-io/angry-bear/internal/adapter"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/judge"
)

func judgeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	adapter.SetRegistryDefaults(home, "angry-bear")
	t.Cleanup(func() { adapter.SetRegistryDefaults("", "") })
	return home
}

func execRoot(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := NewRootCommand()
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestJudgeEnableDisable(t *testing.T) {
	home := judgeHome(t)
	cfgPath := filepath.Join(home, ".angry-bear", "config.json")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte(`{"state_ttl_hours": 7}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "", "judge", "enable")
	if err != nil || !strings.Contains(out, "Judge hooks installed for claude") || !strings.Contains(out, "is on") {
		t.Fatalf("enable: %v\n%s", err, out)
	}
	cfg, _ := os.ReadFile(cfgPath)
	if !strings.Contains(string(cfg), `"enabled": true`) || !strings.Contains(string(cfg), `"state_ttl_hours": 7`) {
		t.Errorf("enable sets judge.enabled and keeps the rest: %s", cfg)
	}
	settings, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if !strings.Contains(string(settings), "angry-bear judge hook claude") || !strings.Contains(string(settings), "PostToolUse") {
		t.Errorf("enable installs the hooks: %s", settings)
	}
	out, err = execRoot(t, "", "judge", "disable")
	if err != nil || !strings.Contains(out, "Judge hooks removed for claude") {
		t.Fatalf("disable: %v\n%s", err, out)
	}
	cfg, _ = os.ReadFile(cfgPath)
	settings, _ = os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if !strings.Contains(string(cfg), `"enabled": false`) || strings.Contains(string(settings), "judge hook") {
		t.Errorf("disable turns it off and removes the hooks: %s %s", cfg, settings)
	}
	if err := os.WriteFile(cfgPath, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "", "judge", "enable"); err == nil {
		t.Error("a malformed config is an error, never overwritten")
	}
}

func TestJudgeEnableNoAgent(t *testing.T) {
	home := judgeHome(t)
	if err := os.RemoveAll(filepath.Join(home, ".claude")); err != nil {
		t.Fatal(err)
	}
	out, err := execRoot(t, "", "judge", "enable")
	if err != nil || !strings.Contains(out, "no agent that can host the judge") {
		t.Errorf("enable with no agent: %v %s", err, out)
	}
}

func TestJudgeStatus(t *testing.T) {
	judgeHome(t)
	dir := t.TempDir()
	t.Chdir(dir)
	out, err := execRoot(t, "", "judge", "status")
	if err != nil || !strings.Contains(out, "Commit judge: off") || !strings.Contains(out, "checker claude-opus-5-5 (medium effort), parent claude-opus-5-5 (medium effort)") || !strings.Contains(out, "skill map:   none") {
		t.Errorf("status: %v\n%s", err, out)
	}
}

func TestJudgeHookCommand(t *testing.T) {
	judgeHome(t)
	in := `{"hook_event_name":"PreToolUse","session_id":"s","tool_name":"Bash","tool_input":{"command":"ls"},"cwd":"` + filepath.ToSlash(t.TempDir()) + `"}`
	out, err := execRoot(t, in, "judge", "hook", "claude")
	if err != nil || out != "" {
		t.Errorf("a non-push is allowed: %v %q", err, out)
	}
	if _, err := execRoot(t, "not json", "judge", "hook"); err != nil {
		t.Errorf("unreadable input fails open: %v", err)
	}
	if _, err := execRoot(t, in, "judge", "hook", "cursor"); err == nil {
		t.Error("an adapter that cannot host the judge is an error")
	}
	if _, err := execRoot(t, in, "judge", "hook", "nope"); err == nil {
		t.Error("an unknown adapter is an error")
	}
	t.Setenv(judge.EnvJudge, "1")
	if out, err := execRoot(t, `{"tool_input":{"command":"git push"}}`, "judge", "hook"); err != nil || out != "" {
		t.Errorf("a judge session's own calls are allowed: %v %q", err, out)
	}
}

func TestJudgeHookDeniesAPushUnderInvalidSettings(t *testing.T) {
	for _, tt := range []struct{ judge, key string }{
		{`{"enabled": true, "parent_effort": "extreme"}`, "parent_effort"},
		{`{"enabled": true, "checker_model": "sonnet"}`, "checker_model"},
	} {
		home := judgeHome(t)
		cfgPath := filepath.Join(home, ".angry-bear", "config.json")
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfgPath, []byte(`{"judge": `+tt.judge+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		repo := t.TempDir()
		if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
		in := `{"hook_event_name":"PreToolUse","session_id":"s","tool_name":"Bash","tool_input":{"command":"git push"},"cwd":"` + filepath.ToSlash(repo) + `"}`
		out, err := execRoot(t, in, "judge", "hook", "claude")
		if err != nil || !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, tt.key) {
			t.Errorf("judge %s: got %v %s, want a deny naming %s", tt.judge, err, out, tt.key)
		}
	}
}

func TestWriteJudgeDecision(t *testing.T) {
	a := &adapter.ClaudeAdapter{}
	for _, tt := range []struct {
		d    judge.Decision
		want string
	}{
		{judge.Decision{Deny: true, Message: "no"}, `"permissionDecision":"deny"`},
		{judge.Decision{Context: "warn"}, `"additionalContext":"warn"`},
		{judge.Decision{}, ""},
	} {
		cmd := NewJudgeCommand()
		out := new(bytes.Buffer)
		cmd.SetOut(out)
		if err := writeJudgeDecision(cmd, a, tt.d); err != nil {
			t.Fatal(err)
		}
		if tt.want == "" && out.Len() != 0 || !strings.Contains(out.String(), tt.want) {
			t.Errorf("decision %+v wrote %q", tt.d, out.String())
		}
	}
}

func TestJudgeRunCommand(t *testing.T) {
	judgeHome(t)
	dir := t.TempDir()
	job := judge.Job{Top: dir, Bin: filepath.Join(dir, "no-such-claude"), VerdictFile: filepath.Join(dir, "verdict.json"), LockFile: filepath.Join(dir, "lock")}
	data, _ := json.Marshal(job)
	jobFile := filepath.Join(dir, "job.json")
	if err := os.WriteFile(jobFile, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "", "judge", "run", jobFile); err != nil {
		t.Fatal(err)
	}
	v, _ := os.ReadFile(job.VerdictFile)
	if !strings.Contains(string(v), `"verdict":"error"`) || !strings.Contains(string(v), "parent") {
		t.Errorf("a parent that cannot run writes an error verdict: %s", v)
	}
	if _, err := execRoot(t, "", "judge", "run", jobFile); err == nil {
		t.Error("a missing job is an error")
	}
	if err := os.WriteFile(jobFile, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := execRoot(t, "", "judge", "run", jobFile); err == nil {
		t.Error("a malformed job is an error")
	}
}

func TestJudgePlanCommand(t *testing.T) {
	judgeHome(t)
	dir := t.TempDir()
	git := func(args ...string) string {
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "x")
	t.Chdir(dir)
	if _, err := execRoot(t, "", "judge", "plan", "HEAD", "HEAD"); err == nil || !strings.Contains(err.Error(), "no skill map") {
		t.Errorf("a repository with no skill map: %v", err)
	}
	t.Chdir(t.TempDir())
	if _, err := execRoot(t, "", "judge", "plan", "a", "b"); err == nil {
		t.Error("outside a repository is an error")
	}
}

func gitRepoWithOrigin(t *testing.T, remote string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", remote}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func TestLoadJudgeSkipsBeforeReadingTheRepo(t *testing.T) {
	home := judgeHome(t)
	top := gitRepoWithOrigin(t, "git@github.com:skip-org/broken.git")
	if err := os.MkdirAll(filepath.Join(top, ".angry-bear"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, ".angry-bear", "skill_enforcement.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetSkipped(home, "skip-org/broken", true); err != nil {
		t.Fatal(err)
	}

	s, _, err := loadJudge(top)
	if err != nil {
		t.Fatalf("got error %v, want a skipped repository to load nothing", err)
	}
	if !s.Skipped {
		t.Error("got Skipped false, want true")
	}
}

func TestLoadJudgeNamesTheProject(t *testing.T) {
	judgeHome(t)
	top := gitRepoWithOrigin(t, "git@github.com:acme/widgets.git")
	s, _, err := loadJudge(top)
	if err != nil {
		t.Fatal(err)
	}
	if s.Project != "acme/widgets" {
		t.Errorf("got project %q, want acme/widgets", s.Project)
	}
}
