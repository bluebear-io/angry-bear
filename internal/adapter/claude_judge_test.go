package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

// TestHelperClaude is not a test: run as a subprocess, it fakes the claude
// CLI (the Go helper-process pattern).
func TestHelperClaude(t *testing.T) {
	if os.Getenv("FAKE_CLAUDE") == "" {
		return
	}
	prompt, _ := io.ReadAll(os.Stdin)
	switch os.Getenv("FAKE_CLAUDE") {
	case "ok":
		if os.Getenv(judge.EnvJudge) != "1" {
			fmt.Print("not marked as a judge session")
			os.Exit(0)
		}
		out, _ := json.Marshal(map[string]any{"type": "result", "result": "echo:" + string(prompt), "total_cost_usd": 0.12})
		fmt.Println(string(out))
		os.Exit(0)
	default:
		fmt.Fprint(os.Stderr, "it broke")
		os.Exit(3)
	}
}

func fakeClaude(t *testing.T, mode string) *ClaudeJudgeRunner {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return &ClaudeJudgeRunner{Bin: exe, Env: []string{"FAKE_CLAUDE=" + mode}}
}

func TestClaudeJudgeRunner(t *testing.T) {
	req := judge.SessionRequest{Model: "claude-sonnet-5-5", Effort: "medium", Prompt: "judge this", Dir: t.TempDir()}
	res := runHelper(fakeClaude(t, "ok"), req)
	if res.Err != nil || res.Text != "echo:judge this" || res.CostUSD == nil || *res.CostUSD != 0.12 {
		t.Errorf("result = %+v", res)
	}
	bad := runHelper(fakeClaude(t, "fail"), req)
	if bad.Err == nil || !strings.Contains(bad.Err.Error(), "it broke") {
		t.Errorf("a failing CLI is an error with its stderr: %+v", bad)
	}
}

// runHelper runs r with the test binary limited to the helper test.
func runHelper(r *ClaudeJudgeRunner, req judge.SessionRequest) judge.SessionResult {
	return r.run(context.Background(), req, []string{"-test.run=^TestHelperClaude$", "--"})
}

func TestJudgeArgs(t *testing.T) {
	args := strings.Join(JudgeArgs(judge.SessionRequest{Model: "opus", Effort: "high", Prompt: "secret prompt", ReadDirs: []string{"/skills"}}), " ")
	for _, want := range []string{"-p", "--output-format stream-json", "--verbose", "--model opus", "--effort high", "--allowedTools Read,Grep,Glob", "--disallowedTools Bash,Edit,Write", "--add-dir /skills"} {
		if !strings.Contains(args, want) {
			t.Errorf("args lack %q: %s", want, args)
		}
	}
	if strings.Contains(args, "secret prompt") {
		t.Error("the prompt goes on stdin, never as an argument")
	}
}

func TestJudgeRunnerRejectsAnEmptyModelOrEffort(t *testing.T) {
	r := &ClaudeJudgeRunner{Bin: "/nonexistent/claude"}
	for _, req := range []judge.SessionRequest{{Effort: "medium"}, {Model: "claude-opus-5-5"}} {
		res := r.Run(context.Background(), req)
		if res.Err == nil || !strings.Contains(res.Err.Error(), "needs a model and an effort") {
			t.Errorf("Run(%+v) error = %v, want one saying it needs a model and an effort", req, res.Err)
		}
	}
}

func TestJudgeHookInstall(t *testing.T) {
	home := t.TempDir()
	a := &ClaudeAdapter{HomeDir: home, BinaryPath: "/usr/local/bin/angry-bear"}
	if err := a.UninstallJudgeHook(); err != nil {
		t.Fatalf("uninstall with no settings: %v", err)
	}
	if err := a.InstallHook(""); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := a.InstallJudgeHook(); err != nil {
			t.Fatal(err)
		}
	}
	settings := readHooks(t, a)
	if n := len(settings["PreToolUse"]); n != 2 {
		t.Errorf("PreToolUse keeps the enforcement hook and adds the judge once: %d", n)
	}
	post := settings["PostToolUse"]
	if len(post) != 1 || !strings.Contains(fmt.Sprint(post[0]), "/usr/local/bin/angry-bear judge hook claude") || !strings.Contains(fmt.Sprint(post[0]), judgeMatcher) {
		t.Errorf("PostToolUse = %v", post)
	}
	if err := a.UninstallJudgeHook(); err != nil {
		t.Fatal(err)
	}
	settings = readHooks(t, a)
	if len(settings["PreToolUse"]) != 1 || len(settings["PostToolUse"]) != 0 {
		t.Errorf("uninstall removes only the judge: %v", settings)
	}
	if !strings.Contains(fmt.Sprint(settings["PreToolUse"][0]), "angry-bear hook claude") {
		t.Error("the enforcement hook stays")
	}
}

func readHooks(t *testing.T, a *ClaudeAdapter) map[string][]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(a.HomeDir, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Hooks map[string][]any `json:"hooks"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s.Hooks
}

func TestJudgeHookInstallBadSettings(t *testing.T) {
	home := t.TempDir()
	a := &ClaudeAdapter{HomeDir: home}
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.GlobalConfigPath(), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if a.InstallJudgeHook() == nil || a.UninstallJudgeHook() == nil {
		t.Error("malformed settings are an error, never overwritten")
	}
}

func TestClaudeJudgeIO(t *testing.T) {
	a := &ClaudeAdapter{}
	if !a.IsPostToolUse(&HookInput{RawInput: map[string]any{"hook_event_name": "PostToolUse"}}) {
		t.Error("PostToolUse is recognised")
	}
	if a.IsPostToolUse(&HookInput{RawInput: map[string]any{"hook_event_name": "PreToolUse"}}) {
		t.Error("PreToolUse is not PostToolUse")
	}
	out, err := a.FormatContext("warn me")
	if err != nil || !strings.Contains(string(out), `"additionalContext":"warn me"`) || !strings.Contains(string(out), `"hookEventName":"PostToolUse"`) {
		t.Errorf("context = %s %v", out, err)
	}
	var _ JudgeAdapter = a
	if _, ok := a.JudgeRunner("claude").(*ClaudeJudgeRunner); !ok {
		t.Error("the runner is the claude CLI's")
	}
}
