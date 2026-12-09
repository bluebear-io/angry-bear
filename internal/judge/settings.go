// Package judge implements the commit judge: on a `git push` by an AI agent,
// it reviews the pushed change against the skills that cover its files, with
// a few lean checker sessions and one parent judge, and refuses the push only
// for real problems backed by evidence.
//
// The package is agent-agnostic. It sees a normalized hook Input and runs
// model sessions through the Runner interface; adapters supply both.
package judge

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// Defaults of the judge's settings.
const (
	DefaultCheckerModel = "claude-opus-5-5"
	DefaultParentModel  = "claude-opus-5-5"
	DefaultEffort       = "medium"
	DefaultMaxCheckers  = 12
	// DefaultMergeUnderLines: a skill is one reviewer holding all its aspects
	// whatever its files' size (no per-aspect splitting).
	DefaultMergeUnderLines = math.MaxInt
	DefaultConcurrency     = 6
	DefaultMaxDiffBytes    = 1_500_000
	DefaultTimeoutMinutes  = 15
	// DefaultCheckerUSD and DefaultParentUSD are what a session is assumed to
	// cost before the log has any.
	DefaultCheckerUSD = 0.17
	DefaultParentUSD  = 0.37
	// WasteFactor: the checkers stop when they spend this many times their
	// estimate. OneCheckerWasteFactor: or when one costs this many times the
	// average checker.
	WasteFactor           = 2.0
	OneCheckerWasteFactor = 5.0
	// EnvJudge is set in every judge session's environment; the hook allows
	// everything while it is set, so the judge never judges itself.
	EnvJudge = "ANGRY_BEAR_JUDGE"
)

// Settings are the judge's resolved settings: every field has a value.
type Settings struct {
	Enabled bool
	// Skipped is true when the user skipped the repository: it gets no judging.
	Skipped bool
	// Project is the repository's project key, recorded with each run so the
	// console can place the run after its checkout is gone.
	Project         string
	CheckerModel    string
	ParentModel     string
	CheckerEffort   string
	ParentEffort    string
	MaxCheckers     int
	MaxUSD          float64
	Concurrency     int
	MergeUnderLines int
	MaxDiffBytes    int
	Timeout         time.Duration
	SeverityPolicy  string
	StateDir        string
	SkillMap        []engine.JudgeSkillPath
	SkillDirs       []string
	IgnoreSkills    []string
	PlanPaths       []string
	PlanSkills      []string
	RequirePlan     bool
	ClaudeBin       string
}

// Resolve fills every zero field of cfg with its default. home is the user's
// home directory; skillPaths are the repository's configured skill paths
// (relative to top unless absolute). An invalid value is an error.
func Resolve(cfg *engine.JudgeConfig, home, top string, skillPaths []string) (Settings, error) {
	err := engine.ValidateJudge(cfg)
	if err != nil {
		return Settings{}, fmt.Errorf("invalid judge settings: %w", err)
	}
	c := engine.JudgeConfig{}
	if cfg != nil {
		c = *cfg
	}
	s := Settings{
		Enabled:         c.Enabled != nil && *c.Enabled,
		CheckerModel:    orString(c.CheckerModel, DefaultCheckerModel),
		ParentModel:     orString(c.ParentModel, DefaultParentModel),
		CheckerEffort:   orString(c.CheckerEffort, DefaultEffort),
		ParentEffort:    orString(c.ParentEffort, DefaultEffort),
		MaxCheckers:     orInt(c.MaxCheckers, DefaultMaxCheckers),
		MaxUSD:          math.Inf(1), // no cost cap: a big push's cost is paid and logged
		Concurrency:     orInt(c.Concurrency, DefaultConcurrency),
		MergeUnderLines: orInt(c.MergeUnderLines, DefaultMergeUnderLines),
		MaxDiffBytes:    orInt(c.MaxDiffBytes, DefaultMaxDiffBytes),
		Timeout:         time.Duration(orInt(c.TimeoutMinutes, DefaultTimeoutMinutes)) * time.Minute,
		SeverityPolicy:  orString(c.SeverityPolicy, DefaultSeverityPolicy),
		StateDir:        StateDir(cfg, home),
		SkillMap:        c.SkillMap,
		IgnoreSkills:    c.IgnoreSkills,
		PlanPaths:       c.PlanPaths,
		PlanSkills:      c.PlanSkills,
		RequirePlan:     c.RequirePlan != nil && *c.RequirePlan,
		ClaudeBin:       orString(c.ClaudeBin, "claude"),
	}
	if c.MaxUSD > 0 {
		s.MaxUSD = c.MaxUSD
	}
	dirs := c.SkillDirs
	if len(dirs) == 0 {
		dirs = append(append([]string{}, skillPaths...), filepath.Join(home, ".claude", "skills"))
	}
	for _, d := range dirs {
		if !filepath.IsAbs(d) {
			d = filepath.Join(top, d)
		}
		s.SkillDirs = append(s.SkillDirs, d)
	}
	return s, nil
}

// StateDir is where the judge keeps its state. It does not validate cfg, so
// recorded runs stay readable while the model or effort settings are invalid.
func StateDir(cfg *engine.JudgeConfig, home string) string {
	if cfg != nil && cfg.StateDir != "" {
		return cfg.StateDir
	}
	return filepath.Join(home, ".angry-bear", "judge")
}

// LogFile is the judge's log of sessions and runs (JSON lines).
func (s Settings) LogFile() string { return filepath.Join(s.StateDir, "judge.log") }

func orString(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func orInt(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

// ensureDir creates dir; an error is returned with context.
func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}
