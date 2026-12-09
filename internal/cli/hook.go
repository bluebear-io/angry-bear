// hook.go implements the angry-bear hook command for PreToolUse enforcement.
// It is invoked by AI agents on every tool use as a pre-tool-use hook.
// The command reads JSON from stdin, determines whether the operation should
// be allowed or blocked based on enforcement rules and loaded skills, and
// writes the appropriate response to stdout.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bluebear-io/angry-bear/internal/adapter"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/bluebear-io/angry-bear/internal/state"
	"github.com/spf13/cobra"
)

// maxStdinSize is the maximum number of bytes read from stdin (5MB).
// Anything beyond this is likely malformed or adversarial input.
const maxStdinSize = 5 * 1024 * 1024

// ExitError is returned when the hook needs the process to exit with a
// specific code (e.g., exit code 2 to signal a block to Cursor).
// The caller in main.go checks for this error and calls os.Exit(e.Code).
type ExitError struct {
	Code int
}

// Error returns a human-readable description of the exit code request.
func (e *ExitError) Error() string {
	return fmt.Sprintf("exit code %d", e.Code)
}

// NewHookCommand returns the hook subcommand that runs as a PreToolUse hook
// for AI agents. It reads JSON from stdin, evaluates enforcement rules, and
// writes allow/deny JSON to stdout.
func NewHookCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Run as a PreToolUse hook for AI agents",
		RunE:  runHook,
		// The hook is machine-facing: its stdout/stderr are consumed by the
		// agent (e.g. Cursor reads a deny as exit code 2). Cobra must not print
		// usage or the returned error, or that text leaks into the agent's view.
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.Flags().String("agent", "", "Agent adapter to use (claude, cursor)")
	return cmd
}

// runHook is the main hook handler that orchestrates the enforcement flow.
// It reads stdin, selects an adapter, parses the input, checks enforcement
// rules, and writes the appropriate response to stdout.
func runHook(cmd *cobra.Command, args []string) error {
	// Determine verbosity from the root command's --verbose flag.
	verbose, _ := cmd.Flags().GetBool("verbose")
	logLevel := slog.LevelWarn
	if verbose {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: logLevel}))

	// Step 1: Read stdin with size limit.
	stdinReader := cmd.InOrStdin()
	limitedReader := io.LimitReader(stdinReader, maxStdinSize+1)
	stdinBytes, err := io.ReadAll(limitedReader)
	if err != nil {
		return fmt.Errorf("reading stdin: %w", err)
	}
	if len(stdinBytes) > maxStdinSize {
		return fmt.Errorf("stdin exceeds maximum size of %d bytes", maxStdinSize)
	}
	logger.Debug("read stdin", "bytes", len(stdinBytes))

	// Step 2: Select adapter.
	// Accept agent as positional arg ("angry-bear hook cursor") or flag ("--agent cursor").
	agentFlag, _ := cmd.Flags().GetString("agent")
	if agentFlag == "" && len(args) > 0 {
		agentFlag = args[0]
	}
	registry := adapter.NewRegistry()

	var hookAdapter adapter.HookAdapter
	if agentFlag != "" {
		hookAdapter, err = registry.Get(agentFlag)
		if err != nil {
			return fmt.Errorf("selecting adapter: %w", err)
		}
		logger.Debug("adapter selected via --agent flag", "adapter", hookAdapter.Name())
	} else {
		hookAdapter, err = registry.AutoDetect(stdinBytes)
		if err != nil {
			return fmt.Errorf("auto-detecting adapter: %w", err)
		}
		logger.Debug("adapter auto-detected", "adapter", hookAdapter.Name())
	}

	// Step 3: Parse input.
	hookInput, err := hookAdapter.ParseInput(bytes.NewReader(stdinBytes))
	if err != nil {
		return fmt.Errorf("parsing input: %w", err)
	}
	logger.Debug("parsed input",
		"session_id", hookInput.SessionID,
		"tool_name", hookInput.ToolName,
		"file_path", hookInput.FilePath,
		"command", hookInput.Command,
		"cwd", hookInput.Cwd,
	)

	// Step 4: Resolve project root and repo identity.
	projectRoot := engine.ResolveProjectRoot(hookInput.Cwd)
	logger.Debug("resolved project root", "root", projectRoot)

	repo := engine.ResolveRepoIdentity(projectRoot)
	projectKey := project.KeyFrom(projectRoot, repo)
	globalDefaults, err := engine.LoadGlobalDefaults()
	if err != nil {
		logger.Warn("failed to load global config for the skip list", "error", err)
	}
	if engine.IsSkipped(globalDefaults, projectKey) {
		logger.Debug("project is skipped", "key", projectKey)
		return writeAllow(cmd, hookAdapter)
	}
	recordHome, err := os.UserHomeDir()
	if err != nil {
		logger.Warn("failed to get home directory for project record", "error", err)
	} else {
		err = project.Record(recordHome, projectKey, projectRoot, hookInput.Agent, time.Now().UTC())
		if err != nil {
			logger.Warn("failed to record project", "root", projectRoot, "error", err)
		}
	}

	repoConfigDir := ""
	if repo != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			logger.Warn("failed to get home directory for repo config", "error", err)
		} else {
			repoConfigDir = engine.RepoConfigDir(home, repo)
			if err := os.MkdirAll(repoConfigDir, 0o755); err != nil {
				logger.Warn("failed to create repo config directory", "path", repoConfigDir, "error", err)
			}
			logger.Debug("resolved repo identity", "slug", repo.Slug, "configDir", repoConfigDir)
		}
	}

	// Resolve state directory — always under ~/.angry-bear/repos/{hash}/state/.
	stateBaseDir := engine.ResolveStateDir(projectRoot)

	// Step 5: Check for skill invocation (short-circuit).
	skillName, isSkill := hookAdapter.DetectSkillInvocation(hookInput)
	if isSkill {
		logger.Debug("skill invocation detected", "skill", skillName)
		logSkillEvent(projectRoot, hookInput, skillName, "invoke")
		stateDir := stateBaseDir
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			logger.Warn("failed to create state directory", "error", err)
			// Fail open: allow the skill invocation even if we can't record it.
			return writeAllow(cmd, hookAdapter)
		}
		mgr := state.NewStateManager(stateDir)
		if err := mgr.RecordSkillWithAgent(hookInput.SessionID, skillName, hookInput.Agent); err != nil {
			logger.Warn("failed to record skill invocation", "error", err)
		}
		return writeAllow(cmd, hookAdapter)
	}

	// Step 5b: Check if this is a Read of a SKILL.md file — auto-record the skill.
	// This allows agents without a native Skill tool (like Cursor) to load skills
	// by reading the skill file.
	if hookInput.ToolName == "Read" && hookInput.FilePath != "" {
		if skillName := detectSkillFromPath(hookInput.FilePath); skillName != "" {
			logger.Debug("skill file read detected", "skill", skillName, "path", hookInput.FilePath)
			logSkillEvent(projectRoot, hookInput, skillName, "read")
			stateDir := stateBaseDir
			if err := os.MkdirAll(stateDir, 0o755); err == nil {
				mgr := state.NewStateManager(stateDir)
				if err := mgr.RecordSkillWithAgent(hookInput.SessionID, skillName, hookInput.Agent); err != nil {
					logger.Warn("failed to record skill from file read", "error", err)
				}
			}
			// Don't short-circuit — let the Read proceed normally
		}
	}

	// Step 6: Load enforcement config (merge repo + machine rules).
	rules, err := engine.LoadMergedConfig(projectRoot, repoConfigDir)
	if err != nil {
		logger.Warn("failed to load config, allowing operation", "error", err)
		return writeAllow(cmd, hookAdapter)
	}
	logger.Debug("loaded enforcement rules", "count", len(rules))

	if len(rules) == 0 {
		logger.Debug("no enforcement rules, allowing")
		return writeAllow(cmd, hookAdapter)
	}

	// Step 7: Load session state with skill TTL.
	// Load config from repo-keyed dir (config.json is directly in repoConfigDir, not in a .angry-bear/ subdir)
	globalCfg, cfgErr := engine.LoadGlobalConfigFromDir(repoConfigDir)
	if cfgErr != nil {
		logger.Warn("failed to load global config, using defaults", "error", cfgErr)
		globalCfg = &engine.GlobalConfig{StateTTLHours: 24}
	}
	skillTTL := time.Duration(globalCfg.SkillTTLMinutes) * time.Minute

	stateDir := stateBaseDir
	var invokedSkills map[string]bool
	if _, err := os.Stat(stateDir); err == nil {
		mgr := state.NewStateManager(stateDir)
		// Get all skills first (for expiry detection), then fresh only
		allSkills, _ := mgr.GetInvokedSkills(hookInput.SessionID)
		invokedSkills, err = mgr.GetFreshSkills(hookInput.SessionID, skillTTL)
		if err != nil {
			logger.Warn("failed to read session state, treating as empty", "error", err)
			invokedSkills = make(map[string]bool)
		}
		// Log expired skills (once per skill per session).
		if skillTTL > 0 {
			for skill := range allSkills {
				if !invokedSkills[skill] && !mgr.IsSkillExpired(hookInput.SessionID, skill) {
					logSkillEvent(projectRoot, hookInput, skill, "expired")
					logger.Debug("skill expired", "skill", skill, "ttl_minutes", globalCfg.SkillTTLMinutes)
					if markErr := mgr.MarkSkillExpired(hookInput.SessionID, skill); markErr != nil {
						logger.Warn("failed to mark skill as expired", "skill", skill, "error", markErr)
					}
				}
			}
		}
	} else {
		invokedSkills = make(map[string]bool)
	}
	logger.Debug("loaded invoked skills", "count", len(invokedSkills), "ttl_minutes", globalCfg.SkillTTLMinutes)

	// Step 8: Normalize the file path.
	normalizedPath := engine.NormalizeFilePath(hookInput.FilePath, projectRoot)
	logger.Debug("normalized file path", "original", hookInput.FilePath, "normalized", normalizedPath)

	// Step 9: Evaluate enforcement.
	blockResult := engine.ShouldBlock(rules, hookInput.ToolName, normalizedPath, hookInput.Command, hookInput.Agent, invokedSkills)
	logger.Debug("enforcement decision", "blocked", blockResult.Blocked, "missing", blockResult.Missing)

	// Step 10: Log only enforcement-relevant events (BLOCK or ALLOW with matched rules).
	// Only log enforcement-relevant events — skip actions with no matching rules.
	matched := engine.MatchedSkills(rules, hookInput.ToolName, normalizedPath, hookInput.Command, hookInput.Agent)
	logger.Debug("matched skills for logging", "matched", matched, "tool", hookInput.ToolName, "path", normalizedPath, "command", hookInput.Command)
	if len(matched) > 0 {
		// For BLOCK events, the relevant skills come from blockResult.Missing.
		// For ALLOW events, the relevant skills come from the matched parameter.
		// We pass matchedSkills separately to avoid mutating blockResult.Missing.
		logEvent(projectRoot, hookInput, normalizedPath, blockResult, matched)
	}

	// Step 11: Output response.
	if blockResult.Blocked {
		denyBytes, err := hookAdapter.FormatDeny(blockResult.Reason)
		if err != nil {
			return fmt.Errorf("formatting deny response: %w", err)
		}
		fmt.Fprint(cmd.OutOrStdout(), string(denyBytes))
		logger.Debug("denied tool invocation", "reason", blockResult.Reason)

		// Use adapter-specific exit code for deny responses.
		exitCode := hookAdapter.ExitCodeForDeny()
		if exitCode != 0 {
			return &ExitError{Code: exitCode}
		}
	} else {
		if err := writeAllow(cmd, hookAdapter); err != nil {
			return err
		}
		logger.Debug("allowed tool invocation")
	}

	// Step 12: Trigger throttled pruning (reuses globalCfg loaded in step 7).
	if _, err := os.Stat(stateDir); err == nil {
		ttl := time.Duration(globalCfg.StateTTLHours) * time.Hour
		if pruneErr := state.PruneIfDue(stateDir, ttl); pruneErr != nil {
			logger.Warn("pruning failed", "error", pruneErr)
		}
	}

	return nil
}

// writeAllow writes the allow response to stdout and returns nil.
// For Claude Code, this is empty output (exit 0 with no stdout = allow).
func writeAllow(cmd *cobra.Command, a adapter.HookAdapter) error {
	allowBytes, err := a.FormatAllow()
	if err != nil {
		return fmt.Errorf("formatting allow response: %w", err)
	}
	if len(allowBytes) > 0 {
		fmt.Fprint(cmd.OutOrStdout(), string(allowBytes))
	}
	return nil
}

// detectSkillFromPath checks if a file path points to a skill definition file
// (SKILL.md) and extracts the skill name from the parent directory.
// Examples:
//   - ".claude/skills/run-migration/SKILL.md" → "run-migration"
//   - "/abs/path/.claude/skills/git/SKILL.md" → "git"
//   - "some/other/file.go" → "" (not a skill file)
func detectSkillFromPath(filePath string) string {
	// Normalize to forward slashes
	normalized := strings.ReplaceAll(filePath, "\\", "/")

	// Check if it ends with SKILL.md (case-insensitive base name)
	base := filepath.Base(normalized)
	if !strings.EqualFold(base, "SKILL.md") {
		return ""
	}

	// The skill name is the parent directory of SKILL.md
	// e.g., ".claude/skills/run-migration/SKILL.md" → "run-migration"
	dir := filepath.Dir(normalized)
	skillName := filepath.Base(dir)

	if skillName == "." || skillName == "/" || skillName == "" {
		return ""
	}

	return skillName
}

// logSkillEvent logs a skill load event.
// Format matches logEvent: timestamp | agent | tool | path | action | skill
func logSkillEvent(projectRoot string, input *adapter.HookInput, skillName, method string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	logDir := filepath.Join(home, ".angry-bear")
	os.MkdirAll(logDir, 0o755)
	logPath := filepath.Join(logDir, "events.log")
	projectName := filepath.Base(projectRoot)
	if repo := engine.ResolveRepoIdentity(projectRoot); repo != nil {
		projectName = repo.Slug
	}
	action := "LOAD"
	toolCol := "SKILL-LOAD"
	if method == "expired" {
		action = "EXPIR"
		toolCol = "SKILL-TTL"
	}
	line := fmt.Sprintf("%s | %-12s | %-6s | %-5s | %-10s | %-40s | %-5s | %s\n",
		time.Now().UTC().Format(time.RFC3339),
		projectName,
		input.Agent,
		truncateSessionID(input.SessionID),
		toolCol,
		"",
		action,
		skillName,
	)
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line)
}

// logEvent appends a line to .angry-bear/events.log for every hook invocation.
// Log format: timestamp | agent | tool | path | decision | skills
// For BLOCK events, skills come from result.Missing (the skills that were not loaded).
// For ALLOW events, skills come from matchedSkills (the skills that were required and satisfied).
// Events older than 7 days are pruned on each write.
func logEvent(projectRoot string, input *adapter.HookInput, normalizedPath string, result engine.BlockResult, matchedSkills []string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	logDir := filepath.Join(home, ".angry-bear")
	os.MkdirAll(logDir, 0o755)
	logPath := filepath.Join(logDir, "events.log")
	projectName := filepath.Base(projectRoot)
	if repo := engine.ResolveRepoIdentity(projectRoot); repo != nil {
		projectName = repo.Slug
	}

	decision := "ALLOW"
	skills := matchedSkills
	if result.Blocked {
		decision = "BLOCK"
		skills = result.Missing
	}
	missing := strings.Join(skills, ",")

	line := fmt.Sprintf("%s | %-12s | %-6s | %-5s | %-10s | %-40s | %-5s | %s\n",
		time.Now().UTC().Format(time.RFC3339),
		projectName,
		input.Agent,
		truncateSessionID(input.SessionID),
		input.ToolName,
		normalizedPath,
		decision,
		missing,
	)

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line)
}

// truncateSessionID returns the first 5 characters of a session ID.
func truncateSessionID(id string) string {
	if len(id) > 5 {
		return id[:5]
	}
	return id
}
