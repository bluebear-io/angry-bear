// judge.go implements `angry-bear judge`: the commit judge's switch, its hook
// and its background run.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bluebear-io/angry-bear/internal/adapter"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/spf13/cobra"
)

// NewJudgeCommand returns the judge command and its subcommands.
func NewJudgeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "judge",
		Short: "Review each git push against the skills that cover its files",
		Long: `The commit judge reviews every git push an AI agent makes against the skills
that cover the pushed files, with lean checker sessions and one parent judge
(the agent's own CLI). It refuses a push only for a real problem with evidence;
everything else is a warning. Off by default: run 'angry-bear judge enable'.`,
	}
	cmd.AddCommand(
		&cobra.Command{Use: "enable", Short: "Turn the judge on and install its hooks", RunE: runJudgeEnable},
		&cobra.Command{Use: "disable", Short: "Turn the judge off and remove its hooks", RunE: runJudgeDisable},
		&cobra.Command{Use: "status", Short: "Show the judge's settings for this repository", RunE: runJudgeStatus},
		&cobra.Command{
			Use: "hook [agent]", Short: "Run as the judge's hook (called by the agent)", Args: cobra.MaximumNArgs(1),
			RunE: runJudgeHook, SilenceUsage: true, SilenceErrors: true, Hidden: true,
		},
		&cobra.Command{
			Use: "run <job-file>", Short: "Run one background judging (started by the hook)", Args: cobra.ExactArgs(1),
			RunE: runJudgeRun, Hidden: true,
		},
		&cobra.Command{
			Use: "plan <base> <head>", Short: "Show the checkers a push of base..head would plan, starting nothing",
			Args: cobra.ExactArgs(2), RunE: runJudgePlan,
		},
	)
	return cmd
}

// loadJudge loads the judge's settings and the enforcement rules of the
// repository at top, the same way the enforcement hook loads them. A skipped
// repository loads nothing past the skip list.
func loadJudge(top string) (judge.Settings, []engine.MatchedRule, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return judge.Settings{}, nil, fmt.Errorf("cannot determine home directory: %w", err)
	}
	global, err := engine.LoadGlobalDefaultsFrom(home)
	if err != nil {
		return judge.Settings{}, nil, fmt.Errorf("loading global config: %w", err)
	}
	repo := engine.ResolveRepoIdentity(top)
	key := project.KeyFrom(top, repo)
	if engine.IsSkipped(global, key) {
		return judge.Settings{Skipped: true, Project: key}, nil, nil
	}
	repoConfigDir := ""
	if repo != nil {
		repoConfigDir = engine.RepoConfigDir(home, repo)
	}
	rules, err := engine.LoadMergedConfig(top, repoConfigDir)
	if err != nil {
		return judge.Settings{}, nil, fmt.Errorf("loading rules: %w", err)
	}
	cfg, err := engine.LoadGlobalConfigFromDirWith(home, repoConfigDir)
	if err != nil {
		return judge.Settings{}, nil, fmt.Errorf("loading config: %w", err)
	}
	s, err := judge.Resolve(cfg.Judge, home, top, cfg.SkillPaths)
	if err != nil {
		return judge.Settings{}, nil, err
	}
	s.Project = key
	s.ContextPicks = engine.ContextPicks(global, key)
	return s, rules, nil
}

// setJudgeEnabled writes judge.enabled into ~/.angry-bear/config.json,
// keeping every other key.
func setJudgeEnabled(on bool) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	path := filepath.Join(home, ".angry-bear", "config.json")
	err = engine.UpdateGlobalFile(home, func(cfg map[string]any) {
		j, _ := cfg["judge"].(map[string]any)
		if j == nil {
			j = map[string]any{}
		}
		j["enabled"] = on
		cfg["judge"] = j
	})
	if err != nil {
		return "", fmt.Errorf("updating judge setting: %w", err)
	}
	return path, nil
}

// judgeAdapters are the adapters that host the judge and are present on this
// machine.
func judgeAdapters() ([]adapter.JudgeAdapter, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine home directory: %w", err)
	}
	registry := adapter.NewRegistry()
	var out []adapter.JudgeAdapter
	for _, name := range registry.Names() {
		a, err := registry.Get(name)
		if err != nil {
			continue
		}
		ja, ok := a.(adapter.JudgeAdapter)
		if !ok {
			continue
		}
		if _, err := os.Stat(filepath.Join(home, "."+name)); err != nil {
			continue
		}
		out = append(out, ja)
	}
	return out, nil
}

func runJudgeEnable(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	path, err := setJudgeEnabled(true)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  ✓ judge.enabled = true in %s\n", path)
	adapters, err := judgeAdapters()
	if err != nil {
		return err
	}
	if len(adapters) == 0 {
		fmt.Fprintln(out, "  - no agent that can host the judge was found (Claude Code: ~/.claude)")
	}
	for _, a := range adapters {
		if err := a.InstallJudgeHook(); err != nil {
			fmt.Fprintf(out, "  ! Failed to install the judge hook for %s: %v\n", a.Name(), err)
			continue
		}
		fmt.Fprintf(out, "  ✓ Judge hooks installed for %s\n", a.Name())
	}
	fmt.Fprintln(out, "\nThe commit judge is on. Each git push is reviewed against the skills that cover its files.")
	return nil
}

func runJudgeDisable(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	path, err := setJudgeEnabled(false)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  ✓ judge.enabled = false in %s\n", path)
	adapters, err := judgeAdapters()
	if err != nil {
		return err
	}
	for _, a := range adapters {
		if err := a.UninstallJudgeHook(); err != nil {
			fmt.Fprintf(out, "  ! Failed to remove the judge hook for %s: %v\n", a.Name(), err)
			continue
		}
		fmt.Fprintf(out, "  ✓ Judge hooks removed for %s\n", a.Name())
	}
	fmt.Fprintln(out, "\nThe commit judge is off.")
	return nil
}

func runJudgeStatus(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	top := engine.ResolveProjectRoot(cwd)
	s, rules, err := loadJudge(top)
	if err != nil {
		return err
	}
	if s.Skipped {
		fmt.Fprintf(out, "Commit judge: skipped (%s is on the skip list)\n", s.Project)
		return nil
	}
	state := "off"
	if s.Enabled {
		state = "on"
	}
	fmt.Fprintf(out, "Commit judge: %s\n", state)
	fmt.Fprintf(out, "  models:      checker %s (%s effort), parent %s (%s effort)\n", s.CheckerModel, s.CheckerEffort, s.ParentModel, s.ParentEffort)
	fmt.Fprintf(out, "  budget:      %d checkers, $%g per push; %d at once\n", s.MaxCheckers, s.MaxUSD, s.Concurrency)
	fmt.Fprintf(out, "  state:       %s\n", s.StateDir)
	if m := judge.NewSkillMap(s, rules); m == nil {
		fmt.Fprintln(out, "  skill map:   none (add Edit/Write rules or judge.skill_map): pushes here are not judged")
	} else {
		fmt.Fprintln(out, "  skill map:   yes")
	}
	return nil
}

func runJudgeHook(cmd *cobra.Command, args []string) error {
	name := "claude"
	if len(args) > 0 {
		name = args[0]
	}
	a, err := adapter.NewRegistry().Get(name)
	if err != nil {
		return fmt.Errorf("selecting adapter: %w", err)
	}
	ja, ok := a.(adapter.JudgeAdapter)
	if !ok {
		return fmt.Errorf("the %s adapter cannot host the judge", name)
	}
	data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxStdinSize))
	if err != nil {
		return fmt.Errorf("reading stdin: %w", err)
	}
	// A judge session's own tool calls are never judged.
	if os.Getenv(judge.EnvJudge) == "1" {
		return writeAllow(cmd, a)
	}
	input, err := a.ParseInput(bytes.NewReader(data))
	if err != nil {
		// Fail open: a hook must not break the agent on input it cannot read.
		return writeAllow(cmd, a)
	}
	d := judge.Hook(judge.Input{Post: ja.IsPostToolUse(input), Session: input.SessionID, Command: input.Command, Cwd: input.Cwd},
		judge.Env{Load: loadJudge, Start: startJudgeRun})
	return writeJudgeDecision(cmd, ja, d)
}

func writeJudgeDecision(cmd *cobra.Command, a adapter.JudgeAdapter, d judge.Decision) error {
	switch {
	case d.Deny:
		b, err := a.FormatDeny(d.Message)
		if err != nil {
			return fmt.Errorf("formatting deny response: %w", err)
		}
		fmt.Fprint(cmd.OutOrStdout(), string(b))
		if code := a.ExitCodeForDeny(); code != 0 {
			return &ExitError{Code: code}
		}
		return nil
	case d.Context != "":
		b, err := a.FormatContext(d.Context)
		if err != nil {
			return fmt.Errorf("formatting context: %w", err)
		}
		fmt.Fprint(cmd.OutOrStdout(), string(b))
		return nil
	default:
		return writeAllow(cmd, a)
	}
}

// startJudgeRun starts `angry-bear judge run <job>` detached from the hook.
func startJudgeRun(jobFile string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("finding angry-bear: %w", err)
	}
	c := exec.Command(exe, "judge", "run", jobFile)
	c.Env = append(os.Environ(), judge.EnvJudge+"=1")
	detach(c)
	if err := c.Start(); err != nil {
		return fmt.Errorf("starting the judge: %w", err)
	}
	return c.Process.Release()
}

func runJudgeRun(cmd *cobra.Command, args []string) error {
	jobFile := args[0]
	data, err := os.ReadFile(jobFile)
	if err != nil {
		return fmt.Errorf("reading job: %w", err)
	}
	var head struct {
		Bin string `json:"bin"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return fmt.Errorf("parsing job: %w", err)
	}
	runner := &adapter.ClaudeJudgeRunner{Bin: head.Bin}
	store := judge.NewStore(filepath.Dir(jobFile))
	return judge.RunJobFile(context.Background(), jobFile, runner, store)
}

func runJudgePlan(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	r, err := judge.DryRun(cwd, args[0], args[1], loadJudge)
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding report: %w", err)
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(out))
	return nil
}
