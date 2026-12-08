package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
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
	req := judge.SessionRequest{Model: "sonnet", Prompt: "judge this", Dir: t.TempDir()}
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
	args := strings.Join(JudgeArgs(judge.SessionRequest{Model: "opus", Prompt: "secret prompt", ReadDirs: []string{"/skills"}}), " ")
	for _, want := range []string{"-p", "--output-format stream-json", "--verbose", "--model opus", "--allowedTools Read,Grep,Glob", "--disallowedTools Bash,Edit,Write", "--add-dir /skills"} {
		if !strings.Contains(args, want) {
			t.Errorf("args lack %q: %s", want, args)
		}
	}
	if strings.Contains(args, "secret prompt") {
		t.Error("the prompt goes on stdin, never as an argument")
	}
}
