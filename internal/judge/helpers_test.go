package judge

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// repo is a git repository in a temp dir whose default branch is known as
// origin/main, with a feature branch checked out.
type repo struct {
	t   *testing.T
	dir string
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	dir := t.TempDir()
	r := &repo{t: t, dir: dir}
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "config", "core.autocrlf", "false")
	r.commit("init", map[string]string{"README.md": "hello\n"})
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runGit(t, dir, "checkout", "-q", "-b", "feat")
	// the repository's real path, as git reports it
	r.dir = runGit(t, dir, "rev-parse", "--show-toplevel")
	return r
}

func (r *repo) commit(msg string, files map[string]string) string {
	r.t.Helper()
	for p, body := range files {
		full := filepath.Join(r.dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			r.t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
	runGit(r.t, r.dir, "add", "-A")
	runGit(r.t, r.dir, "commit", "-q", "-m", msg)
	return runGit(r.t, r.dir, "rev-parse", "HEAD")
}

// writeSkill writes skills/<name>/SKILL.md under dir.
func writeSkill(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name, "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const goSkill = `---
name: go
---
# Go

## Principles
Keep it simple.

## Errors
### Wrap
Wrap every error with context.
### Never swallow
Never ignore an error.
`

// testSettings are enabled settings with a skill map go -> **/*.go.
func testSettings(t *testing.T) Settings {
	t.Helper()
	skills := t.TempDir()
	writeSkill(t, skills, "go", goSkill)
	on := true
	s, err := Resolve(&engine.JudgeConfig{
		Enabled:       &on,
		CheckerModel:  "claude-sonnet-5-5",
		ParentModel:   "claude-opus-5-5",
		CheckerEffort: "low",
		ParentEffort:  "high",
		StateDir:      t.TempDir(),
		SkillMap:      []engine.JudgeSkillPath{{Path: "**/*.go", Skill: "go"}},
	}, t.TempDir(), "", nil)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	s.SkillDirs = []string{skills}
	return s
}

func loader(s Settings) func(string) (Settings, []engine.MatchedRule, error) {
	return func(string) (Settings, []engine.MatchedRule, error) { return s, nil, nil }
}

// fakeRunner answers sessions from a function and records them.
type fakeRunner struct {
	mu      sync.Mutex
	calls   []SessionRequest
	answer  func(req SessionRequest) SessionResult
	running int
	peak    int
}

func (f *fakeRunner) Run(_ context.Context, req SessionRequest) SessionResult {
	f.mu.Lock()
	f.calls = append(f.calls, req)
	f.running++
	if f.running > f.peak {
		f.peak = f.running
	}
	f.mu.Unlock()
	res := f.answer(req)
	f.mu.Lock()
	f.running--
	f.mu.Unlock()
	return res
}

func cost(v float64) *float64 { return &v }

const passJSON = `{"verdict":"pass","violations":[]}`
