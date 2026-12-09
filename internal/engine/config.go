// config.go handles loading and merging enforcement configurations from
// user-level and project-level config files. It implements a two-level
// merge strategy: user-level (~/.angry-bear/) rules are loaded first,
// then project-level rules are accumulated by walking up from the start
// directory to the filesystem root or user home directory.
package engine

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/gofrs/flock"
)

// configFileName is the name of the skill enforcement config file.
const configFileName = "skill_enforcement.json"

// configDirName is the name of the angry-bear config directory.
const configDirName = ".angry-bear"

// ConfigOption configures the behavior of LoadConfig.
type ConfigOption func(*configOptions)

// configOptions holds internal options for LoadConfig.
type configOptions struct {
	homeDir string
}

// WithHomeDir overrides the user home directory for testing.
// This avoids relying on os.UserHomeDir() in tests.
func WithHomeDir(dir string) ConfigOption {
	return func(o *configOptions) {
		o.homeDir = dir
	}
}

// LoadConfig loads and merges skill enforcement rules from user-level and
// project-level config files. Returns all accumulated rules.
//
// The loading order is:
//  1. User-level: ~/.angry-bear/skill_enforcement.json
//  2. Project-level: walk up from startDir collecting .angry-bear/skill_enforcement.json
//     files at each directory level, stopping at filesystem root or user home.
//
// Behavior:
//   - Missing config files are silently skipped (fail-open).
//   - Permission-denied on file read is logged as warning and skipped.
//   - Malformed JSON is a hard error (returned to caller).
//   - Unsupported config version is a hard error.
//   - Each rule's Path field is normalized via NormalizeGlob.
func LoadConfig(startDir string, opts ...ConfigOption) ([]MatchedRule, error) {
	options := &configOptions{}
	for _, opt := range opts {
		opt(options)
	}

	// Resolve home directory.
	homeDir := options.homeDir
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			// Cannot determine home directory -- skip user-level config.
			slog.Warn("cannot determine home directory, skipping user-level config", "error", err)
			homeDir = ""
		}
	}

	var allRules []MatchedRule

	// 1. Load user-level config from ~/.angry-bear/skill_enforcement.json.
	if homeDir != "" {
		userConfigPath := filepath.Join(homeDir, configDirName, configFileName)
		rules, err := loadConfigFile(userConfigPath)
		if err != nil {
			return nil, err
		}
		allRules = append(allRules, rules...)
	}

	// 2. Walk up from startDir collecting project-level configs.
	current, err := filepath.Abs(startDir)
	if err != nil {
		current = startDir
	}

	// Normalize home dir for comparison.
	absHome := ""
	if homeDir != "" {
		absHome, _ = filepath.Abs(homeDir)
	}

	for {
		configPath := filepath.Join(current, configDirName, configFileName)
		rules, err := loadConfigFile(configPath)
		if err != nil {
			return nil, err
		}
		allRules = append(allRules, rules...)

		// Stop if we've reached the home directory.
		if absHome != "" && current == absHome {
			break
		}

		// Move to parent directory.
		parent := filepath.Dir(current)
		if parent == current {
			// Reached filesystem root.
			break
		}
		current = parent
	}

	return allRules, nil
}

// loadConfigFile reads and parses a single skill_enforcement.json file.
// Returns nil, nil if the file does not exist or is unreadable (permission denied).
// Returns an error if the file exists but contains malformed JSON or
// an unsupported config version.
func loadConfigFile(path string) ([]MatchedRule, error) {
	return loadConfigFileWithSource(path, SourceMachine)
}

// loadConfigFileWithSource reads and parses a single skill_enforcement.json file,
// tagging each rule with the given source (SourceRepo or SourceMachine).
func loadConfigFileWithSource(path, source string) ([]MatchedRule, error) {
	// Check existence first with os.Stat to avoid unnecessary reads.
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		if os.IsPermission(err) {
			slog.Warn("permission denied reading config, skipping", "path", path)
			return nil, nil
		}
		// Other stat errors -- skip with warning.
		slog.Warn("cannot stat config file, skipping", "path", path, "error", err)
		return nil, nil
	}

	// Read the file.
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsPermission(err) {
			slog.Warn("permission denied reading config file, skipping", "path", path)
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	// Parse JSON.
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("malformed JSON in %s: %w", path, err)
	}

	// Validate config version.
	if cfg.Version != 1 {
		return nil, fmt.Errorf("unsupported config version %d in %s, expected 1", cfg.Version, path)
	}

	// Convert rules to MatchedRules with source tracking and path normalization.
	rules := make([]MatchedRule, 0, len(cfg.Tools))
	for _, rule := range cfg.Tools {
		rule.Path = NormalizeGlob(rule.Path)
		rules = append(rules, MatchedRule{
			Rule:   rule,
			Source: source,
		})
	}

	return rules, nil
}

// loadLegacyConfigFile reads a config file from a pre-rename directory (e.g. .bluebear/).
// It accepts version 0 (missing version field) as valid, treating it as version 1.
// This allows configs created before the version field was introduced to still load.
func loadLegacyConfigFile(path, source string) ([]MatchedRule, error) {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("malformed JSON in %s: %w", path, err)
	}

	// Accept version 0 (missing) or 1 for legacy configs.
	if cfg.Version != 0 && cfg.Version != 1 {
		return nil, fmt.Errorf("unsupported config version %d in %s", cfg.Version, path)
	}

	rules := make([]MatchedRule, 0, len(cfg.Tools))
	for _, rule := range cfg.Tools {
		rule.Path = NormalizeGlob(rule.Path)
		rules = append(rules, MatchedRule{
			Rule:   rule,
			Source: source,
		})
	}

	return rules, nil
}

// RepoPreferences holds per-repo user preferences such as the preferred
// local checkout path. Stored at ~/.angry-bear/repos/{hash}-{slug}/preferences.json.
type RepoPreferences struct {
	PreferredPath string `json:"preferred_path"`
}

// LoadRepoPreferences reads preferences.json from a repo config directory.
// Returns an empty RepoPreferences (not nil) if the file does not exist.
func LoadRepoPreferences(repoConfigDir string) (*RepoPreferences, error) {
	prefsPath := filepath.Join(repoConfigDir, "preferences.json")
	_, err := os.Stat(prefsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &RepoPreferences{}, nil
		}
		return &RepoPreferences{}, nil
	}

	data, err := os.ReadFile(prefsPath)
	if err != nil {
		return nil, fmt.Errorf("reading preferences %s: %w", prefsPath, err)
	}

	var prefs RepoPreferences
	err = json.Unmarshal(data, &prefs)
	if err != nil {
		return nil, fmt.Errorf("malformed JSON in %s: %w", prefsPath, err)
	}

	return &prefs, nil
}

// SaveRepoPreferences writes preferences.json to a repo config directory.
// Creates the directory if it does not exist.
func SaveRepoPreferences(repoConfigDir string, prefs *RepoPreferences) error {
	err := os.MkdirAll(repoConfigDir, 0o755)
	if err != nil {
		return fmt.Errorf("creating repo config dir %s: %w", repoConfigDir, err)
	}

	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling preferences: %w", err)
	}

	prefsPath := filepath.Join(repoConfigDir, "preferences.json")
	err = os.WriteFile(prefsPath, data, 0o644)
	if err != nil {
		return fmt.Errorf("writing preferences %s: %w", prefsPath, err)
	}

	return nil
}

// globalConfigDefaults returns a GlobalConfig with sensible defaults.
func globalConfigDefaults() *GlobalConfig {
	return &GlobalConfig{
		SkillPaths:     []string{".claude/skills"},
		StateTTLHours:  24,
		DefaultAgent:   "*",
		IgnorePatterns: []string{".git", "node_modules", "vendor", "dist", ".next", "__pycache__", ".venv", "build", "target"},
	}
}

// LoadGlobalDefaults reads ~/.angry-bear/config.json (machine-level defaults).
// Returns built-in defaults if the file does not exist.
func LoadGlobalDefaults() (*GlobalConfig, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		slog.Warn("cannot determine home directory for global defaults", "error", err)
		return globalConfigDefaults(), nil
	}
	return LoadGlobalDefaultsFrom(homeDir)
}

// LoadGlobalDefaultsFrom reads <home>/.angry-bear/config.json, or returns the
// built-in defaults if the file does not exist.
func LoadGlobalDefaultsFrom(home string) (*GlobalConfig, error) {
	return loadGlobalConfigFile(GlobalConfigPath(home), globalConfigDefaults())
}

// GlobalConfigPath is the machine-level config.json under home.
func GlobalConfigPath(home string) string {
	return filepath.Join(home, configDirName, "config.json")
}

// LoadGlobalConfig reads project-level config.json from the project root and
// merges it on top of the global defaults from ~/.angry-bear/config.json.
// Project-level non-zero fields override global values.
// Returns defaults if neither file exists.
func LoadGlobalConfig(projectRoot string) (*GlobalConfig, error) {
	base, err := LoadGlobalDefaults()
	if err != nil {
		return nil, fmt.Errorf("loading global defaults: %w", err)
	}
	return mergeProjectConfig(base, projectRoot)
}

func mergeProjectConfig(base *GlobalConfig, projectRoot string) (*GlobalConfig, error) {
	configPath := filepath.Join(projectRoot, configDirName, "config.json")
	project, err := loadGlobalConfigFile(configPath, nil)
	if err != nil {
		return nil, fmt.Errorf("loading project config %s: %w", configPath, err)
	}

	// If no project file was found, return global defaults.
	if project == nil {
		return base, nil
	}

	// Merge: project non-zero fields override global.
	merged := *base
	if len(project.SkillPaths) > 0 {
		merged.SkillPaths = project.SkillPaths
	}
	if project.StateTTLHours != 0 {
		merged.StateTTLHours = project.StateTTLHours
	}
	// SkillTTLMinutes: 0 means "no expiry" so we only override when project
	// explicitly sets a positive value.
	if project.SkillTTLMinutes > 0 {
		merged.SkillTTLMinutes = project.SkillTTLMinutes
	}
	if project.DefaultAgent != "" {
		merged.DefaultAgent = project.DefaultAgent
	}
	if len(project.IgnorePatterns) > 0 {
		merged.IgnorePatterns = project.IgnorePatterns
	}
	merged.Judge = MergeJudge(base.Judge, project.Judge)

	return &merged, nil
}

// loadGlobalConfigFile reads a single config.json file. Returns nil, nil when
// the file does not exist (and defaults is nil). When defaults is non-nil, missing
// files return defaults. Malformed JSON is always an error.
func loadGlobalConfigFile(path string, defaults *GlobalConfig) (*GlobalConfig, error) {
	_, err := os.Stat(path)
	if err != nil {
		// File doesn't exist or can't be read.
		return defaults, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return defaults, nil
	}

	// Keys the file omits keep their defaults: a config.json holding only
	// {"judge":...} must not empty skill_paths.
	var cfg GlobalConfig
	if defaults != nil {
		cfg = *defaults
	}
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("malformed JSON in %s: %w", path, err)
	}

	return &cfg, nil
}

// LoadConfigFromDir loads enforcement rules from a specific directory.
// The directory should contain skill_enforcement.json directly.
// Returns nil rules if the file doesn't exist.
func LoadConfigFromDir(dir string) ([]MatchedRule, error) {
	configPath := filepath.Join(dir, configFileName)
	return loadConfigFile(configPath)
}

// LoadMergedConfig loads enforcement rules from both the project repo directory
// (committed to git, tagged as SourceRepo) and the machine-level config directory
// (local to this machine, tagged as SourceMachine). Rules from both sources are
// merged into a single slice. Repo rules come first.
func LoadMergedConfig(projectRoot, repoConfigDir string) ([]MatchedRule, error) {
	var allRules []MatchedRule

	// Load repo-level rules from {project}/.angry-bear/skill_enforcement.json
	repoPath := filepath.Join(projectRoot, configDirName, configFileName)
	repoRules, err := loadConfigFileWithSource(repoPath, SourceRepo)
	if err != nil {
		return nil, fmt.Errorf("loading repo config %s: %w", repoPath, err)
	}
	allRules = append(allRules, repoRules...)

	// One-time migration: if .bluebear/skill_enforcement.json exists but
	// .angry-bear/skill_enforcement.json does not, copy the rules over.
	// The .bluebear file belongs to the BlueBear handler and stays untouched.
	if len(repoRules) == 0 {
		migrated := MigrateBluebearRules(projectRoot)
		if migrated {
			// Re-load the newly created .angry-bear config.
			repoRules, err = loadConfigFileWithSource(repoPath, SourceRepo)
			if err != nil {
				slog.Warn("failed to load migrated config", "path", repoPath, "error", err)
			} else {
				allRules = append(allRules, repoRules...)
			}
		}
	}

	// Load machine-level rules, skipping any that already exist from repo sources.
	if repoConfigDir != "" {
		machineConfigPath := filepath.Join(repoConfigDir, configFileName)
		machineRules, mErr := loadConfigFileWithSource(machineConfigPath, SourceMachine)
		if mErr != nil {
			slog.Warn("failed to load machine config", "path", machineConfigPath, "error", mErr)
		} else {
			seen := make(map[Rule]bool, len(allRules))
			for _, r := range allRules {
				seen[r.Rule] = true
			}
			for _, mr := range machineRules {
				if !seen[mr.Rule] {
					allRules = append(allRules, mr)
				}
			}
		}
	}

	return allRules, nil
}

// LoadGlobalConfigFromDir reads config.json directly from the given directory.
// Used for repo-keyed config dirs where config.json is at the root level
// (not inside a .angry-bear/ subdirectory).
func LoadGlobalConfigFromDir(dir string) (*GlobalConfig, error) {
	base, err := LoadGlobalDefaults()
	if err != nil {
		return nil, err
	}
	return mergeRepoConfigFile(base, dir)
}

// LoadGlobalConfigFromDirWith is LoadGlobalConfigFromDir with the machine
// defaults read from <home>/.angry-bear/config.json.
func LoadGlobalConfigFromDirWith(home, dir string) (*GlobalConfig, error) {
	base, err := LoadGlobalDefaultsFrom(home)
	if err != nil {
		return nil, fmt.Errorf("loading global defaults: %w", err)
	}
	return mergeRepoConfigFile(base, dir)
}

func mergeRepoConfigFile(base *GlobalConfig, dir string) (*GlobalConfig, error) {
	if dir == "" {
		return base, nil
	}
	configPath := filepath.Join(dir, "config.json")
	project, err := loadGlobalConfigFile(configPath, nil)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return base, nil
	}
	return MergeRepoConfig(base, project), nil
}

// MergeRepoConfig returns base with the non-zero fields of a repo config.json
// applied, as LoadGlobalConfigFromDir merges them. A zero field cannot clear
// a machine value.
func MergeRepoConfig(base, over *GlobalConfig) *GlobalConfig {
	m := *base
	if over.SkillTTLMinutes > 0 {
		m.SkillTTLMinutes = over.SkillTTLMinutes
	}
	if over.StateTTLHours > 0 {
		m.StateTTLHours = over.StateTTLHours
	}
	if over.DefaultAgent != "" {
		m.DefaultAgent = over.DefaultAgent
	}
	if len(over.SkillPaths) > 0 {
		m.SkillPaths = over.SkillPaths
	}
	if len(over.IgnorePatterns) > 0 {
		m.IgnorePatterns = over.IgnorePatterns
	}
	m.Judge = MergeJudge(base.Judge, over.Judge)
	return &m
}

// MigrateBluebearRules copies rules from .bluebear/skill_enforcement.json to
// .angry-bear/skill_enforcement.json if the source exists and the target does not.
// This is a one-time migration — the .bluebear file belongs to the BlueBear handler
// product and is left untouched. Returns true if migration occurred.
func MigrateBluebearRules(projectRoot string) bool {
	bluebearPath := filepath.Join(projectRoot, ".bluebear", configFileName)
	angryBearPath := filepath.Join(projectRoot, configDirName, configFileName)

	// Skip if .bluebear config doesn't exist.
	if _, err := os.Stat(bluebearPath); err != nil {
		return false
	}

	// Skip if .angry-bear config already exists (already migrated).
	if _, err := os.Stat(angryBearPath); err == nil {
		return false
	}

	// Read the .bluebear config (may be version 0 or 1).
	data, err := os.ReadFile(bluebearPath)
	if err != nil {
		slog.Warn("failed to read .bluebear config for migration", "path", bluebearPath, "error", err)
		return false
	}

	var legacyCfg Config
	if err := json.Unmarshal(data, &legacyCfg); err != nil {
		slog.Warn("failed to parse .bluebear config for migration", "path", bluebearPath, "error", err)
		return false
	}

	// Write as angry-bear format with version 1.
	legacyCfg.Version = 1
	outData, err := json.MarshalIndent(legacyCfg, "", "  ")
	if err != nil {
		slog.Warn("failed to marshal migrated config", "error", err)
		return false
	}

	if err := os.MkdirAll(filepath.Join(projectRoot, configDirName), 0o755); err != nil {
		slog.Warn("failed to create .angry-bear directory", "error", err)
		return false
	}

	if err := os.WriteFile(angryBearPath, outData, 0o644); err != nil {
		slog.Warn("failed to write migrated config", "path", angryBearPath, "error", err)
		return false
	}

	slog.Info("migrated rules from .bluebear to .angry-bear", "count", len(legacyCfg.Tools))
	return true
}

// IsSkipped reports whether the project key is on the skip list.
func IsSkipped(g *GlobalConfig, key string) bool {
	if g == nil {
		return false
	}
	return slices.Contains(g.SkippedProjects, key)
}

// UpdateGlobalFile applies edit to the keys of ~/.angry-bear/config.json
// (a missing file is empty) and writes the result back, keeping every key
// edit does not touch.
func UpdateGlobalFile(home string, edit func(map[string]any)) error {
	return UpdateConfigFile(GlobalConfigPath(home), edit)
}

// UpdateConfigFile applies edit to the keys of the JSON object at path (a
// missing file is empty) and replaces the file atomically, so a hook never
// reads a half-written config. Hooks, the console and the CLI are separate
// processes, so the read-edit-write holds a lock file beside path; without it
// two edits at once lose one of them.
func UpdateConfigFile(path string, edit func(map[string]any)) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	lock := flock.New(path + ".lock")
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("locking %s: %w", path, err)
	}
	defer func() {
		err := lock.Unlock()
		if err != nil {
			slog.Warn("unlocking config file", "path", path, "error", err)
		}
	}()
	cfg := map[string]any{}
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	edit(cfg)
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}
	// The temp file lives in dir so the rename stays on one filesystem.
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file in %s: %w", dir, err)
	}
	_, err = tmp.Write(append(out, '\n'))
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o644)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("writing %s: %w", tmp.Name(), err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("replacing %s: %w", path, err)
	}
	return nil
}

// SetSkipped adds or removes key on the skip list, keeping it sorted and unique.
func SetSkipped(home, key string, skipped bool) error {
	return UpdateGlobalFile(home, func(cfg map[string]any) {
		set := map[string]bool{}
		existing, _ := cfg["skipped_projects"].([]any)
		for _, v := range existing {
			if s, ok := v.(string); ok {
				set[s] = true
			}
		}
		if skipped {
			set[key] = true
		} else {
			delete(set, key)
		}
		list := make([]string, 0, len(set))
		for s := range set {
			list = append(list, s)
		}
		sort.Strings(list)
		cfg["skipped_projects"] = list
	})
}

// ContextPicks are the files picked for the root judge of the project key.
func ContextPicks(g *GlobalConfig, key string) []string {
	if g == nil {
		return nil
	}
	return g.JudgeContext[key]
}

// SetContextPicks replaces the root judge's picked files of the project key;
// no paths removes the key. Every path must stay inside the repository.
func SetContextPicks(home, key string, paths []string) error {
	for _, p := range paths {
		err := ValidateContextPath(p)
		if err != nil {
			return err
		}
	}
	return UpdateGlobalFile(home, func(cfg map[string]any) {
		picks, _ := cfg["judge_context"].(map[string]any)
		if picks == nil {
			picks = map[string]any{}
		}
		if len(paths) == 0 {
			delete(picks, key)
		} else {
			picks[key] = slices.Clone(paths)
		}
		if len(picks) == 0 {
			delete(cfg, "judge_context")
			return
		}
		cfg["judge_context"] = picks
	})
}

// ValidateContextPath rejects a picked path that is not a clean,
// slash-separated path inside the repository root.
func ValidateContextPath(p string) error {
	if p == "" || p == "." {
		return fmt.Errorf("context file %q: name a file in the repository", p)
	}
	if filepath.IsAbs(p) || path.IsAbs(p) || strings.Contains(p, `\`) {
		return fmt.Errorf("context file %q: must be relative to the repository root", p)
	}
	if path.Clean(p) != p {
		return fmt.Errorf("context file %q: must be a clean path (%q)", p, path.Clean(p))
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		return fmt.Errorf("context file %q: must stay inside the repository", p)
	}
	return nil
}
