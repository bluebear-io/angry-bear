// claude_judge.go holds the Claude Code side of the commit judge: the judge's
// hook entries in Claude's settings, the PostToolUse context format, and the
// runner that runs a judge session through the `claude` CLI.
package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

// JudgeAdapter is implemented by adapters that can host the commit judge.
type JudgeAdapter interface {
	HookAdapter
	// IsPostToolUse reports whether the hook call came after the tool ran.
	IsPostToolUse(input *HookInput) bool
	// FormatContext returns the output that hands text to the agent after a
	// tool ran.
	FormatContext(text string) ([]byte, error)
	// InstallJudgeHook adds the judge's hook entries to the agent's config.
	InstallJudgeHook() error
	// UninstallJudgeHook removes the judge's hook entries.
	UninstallJudgeHook() error
	// JudgeRunner returns the runner of judge sessions; bin is the CLI to run.
	JudgeRunner(bin string) judge.Runner
}

// judgeMatcher is the tools whose calls the judge sees: the shell tools.
const judgeMatcher = "Bash|PowerShell"

// judgeEvents are the hook events the judge is installed on.
var judgeEvents = []string{"PreToolUse", "PostToolUse"}

// IsPostToolUse reports whether input is a PostToolUse call.
func (a *ClaudeAdapter) IsPostToolUse(input *HookInput) bool {
	ev, _ := input.RawInput["hook_event_name"].(string)
	return ev == "PostToolUse"
}

// FormatContext returns a PostToolUse answer that hands text to Claude.
func (a *ClaudeAdapter) FormatContext(text string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName":     "PostToolUse",
			"additionalContext": text,
		},
	})
}

func isJudgeHook(cmd string) bool {
	return strings.Contains(cmd, "angry-bear") && strings.Contains(cmd, " judge hook")
}

func entryHasJudge(entry any) bool {
	m, ok := entry.(map[string]any)
	if !ok {
		return false
	}
	hooks, ok := m["hooks"].([]any)
	if !ok {
		return false
	}
	for _, h := range hooks {
		hm, ok := h.(map[string]any)
		if !ok {
			continue
		}
		if cmd, ok := hm["command"].(string); ok && isJudgeHook(cmd) {
			return true
		}
	}
	return false
}

func (a *ClaudeAdapter) readSettings() (map[string]any, error) {
	settings := map[string]any{}
	data, err := os.ReadFile(a.GlobalConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return settings, nil
		}
		return nil, fmt.Errorf("reading settings.json: %w", err)
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("parsing settings.json: %w", err)
	}
	return settings, nil
}

func (a *ClaudeAdapter) writeSettings(settings map[string]any) error {
	path := a.GlobalConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating .claude directory: %w", err)
	}
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling settings.json: %w", err)
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}

// InstallJudgeHook adds the judge's PreToolUse and PostToolUse entries to the
// global Claude Code settings. It is idempotent.
func (a *ClaudeAdapter) InstallJudgeHook() error {
	settings, err := a.readSettings()
	if err != nil {
		return err
	}
	hooks, ok := settings["hooks"].(map[string]any)
	if !ok {
		hooks = map[string]any{}
		settings["hooks"] = hooks
	}
	command := resolveAngryBearCommand(a.BinaryPath) + " judge hook claude"
	for _, ev := range judgeEvents {
		list, _ := hooks[ev].([]any)
		found := false
		for _, e := range list {
			if entryHasJudge(e) {
				found = true
				break
			}
		}
		if found {
			continue
		}
		hooks[ev] = append(list, map[string]any{
			"matcher": judgeMatcher,
			"hooks":   []any{map[string]any{"type": "command", "command": command}},
		})
	}
	return a.writeSettings(settings)
}

// UninstallJudgeHook removes the judge's entries from the global settings.
func (a *ClaudeAdapter) UninstallJudgeHook() error {
	if _, err := os.Stat(a.GlobalConfigPath()); os.IsNotExist(err) {
		return nil
	}
	settings, err := a.readSettings()
	if err != nil {
		return err
	}
	hooks, ok := settings["hooks"].(map[string]any)
	if !ok {
		return nil
	}
	for _, ev := range judgeEvents {
		list, ok := hooks[ev].([]any)
		if !ok {
			continue
		}
		kept := []any{}
		for _, e := range list {
			if !entryHasJudge(e) {
				kept = append(kept, e)
			}
		}
		hooks[ev] = kept
	}
	return a.writeSettings(settings)
}

// JudgeRunner returns a runner of judge sessions through the claude CLI.
func (a *ClaudeAdapter) JudgeRunner(bin string) judge.Runner {
	return &ClaudeJudgeRunner{Bin: bin}
}

// ClaudeJudgeRunner runs one judge session with the claude CLI: print mode,
// JSON output, read-only tools, the prompt on stdin (a long prompt can pass
// the command-line limit of Windows).
type ClaudeJudgeRunner struct {
	Bin string
	// Env is extra environment for the CLI (tests set it).
	Env []string
}

// JudgeArgs are the claude CLI's arguments for one session.
func JudgeArgs(req judge.SessionRequest) []string {
	args := []string{
		"-p", "--output-format", "json", "--model", req.Model,
		"--allowedTools", "Read,Grep,Glob",
		"--disallowedTools", "Bash,Edit,Write,NotebookEdit,WebFetch,WebSearch",
	}
	for _, d := range req.ReadDirs {
		args = append(args, "--add-dir", d)
	}
	return args
}

// Run runs the session and reads the CLI's JSON envelope.
func (r *ClaudeJudgeRunner) Run(ctx context.Context, req judge.SessionRequest) judge.SessionResult {
	return r.run(ctx, req, nil)
}

// run runs the CLI with pre before its arguments (tests point it at a fake).
func (r *ClaudeJudgeRunner) run(ctx context.Context, req judge.SessionRequest, pre []string) judge.SessionResult {
	bin := r.Bin
	if bin == "" {
		bin = "claude"
	}
	cmd := exec.CommandContext(ctx, bin, append(pre, JudgeArgs(req)...)...)
	cmd.Dir = req.Dir
	cmd.Env = append(append(os.Environ(), judge.EnvJudge+"=1"), r.Env...)
	cmd.Stdin = strings.NewReader(req.Prompt)
	hideWindow(cmd)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		return judge.SessionResult{Err: fmt.Errorf("claude: %w: %s", err, msg)}
	}
	return ParseClaudeEnvelope(out.String())
}

// ParseClaudeEnvelope reads `claude -p --output-format json` output: its
// result text and cost. Output that is not the envelope is the text itself.
func ParseClaudeEnvelope(stdout string) judge.SessionResult {
	var env struct {
		Result  *string  `json:"result"`
		CostUSD *float64 `json:"total_cost_usd"`
		IsError bool     `json:"is_error"`
	}
	if json.Unmarshal([]byte(stdout), &env) != nil || env.Result == nil {
		return judge.SessionResult{Text: stdout}
	}
	res := judge.SessionResult{Text: *env.Result, CostUSD: env.CostUSD}
	if env.IsError {
		res.Err = fmt.Errorf("claude reported an error: %s", *env.Result)
	}
	return res
}
