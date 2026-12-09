// Package engine implements the core skill enforcement logic for angry-bear.
// It handles rule matching, config loading, and the ShouldBlock decision.
package engine

import (
	"fmt"
	"slices"
	"strings"
)

// Rule represents a single enforcement rule from the config file.
//
// A rule matches a tool invocation when ALL of its non-wildcard conditions
// hold (Tool, Path, Command, Agent are AND-ed together). Command matches
// against the shell command string of command-running tools (e.g. Bash), so a
// rule can require a skill before an agent runs `git`, `aws`, `terraform`, etc.
type Rule struct {
	Tool    string `json:"tool"`
	Path    string `json:"path"`
	Command string `json:"command,omitempty"`
	Skill   string `json:"skill"`
	Agent   string `json:"agent"`
}

// IsFileCheck reports whether r maps the files under its path to its skill:
// the rules the commit judge's skill map is built from and the console shows
// as a skill's checks.
func (r Rule) IsFileCheck() bool {
	if r.Command != "" || r.Path == "" || r.Skill == "" {
		return false
	}
	switch r.Tool {
	case "Edit", "Write", "MultiEdit", "*", "":
		return true
	}
	return false
}

// Config represents the enforcement configuration file.
type Config struct {
	Version int    `json:"version"`
	Tools   []Rule `json:"tools"`
}

// GlobalConfig represents the global angry-bear configuration.
type GlobalConfig struct {
	SkillPaths      []string `json:"skill_paths"`
	StateTTLHours   int      `json:"state_ttl_hours"`
	SkillTTLMinutes int      `json:"skill_ttl_minutes"`
	DefaultAgent    string   `json:"default_agent"`
	IgnorePatterns  []string `json:"ignore_patterns"`
	// Judge configures the commit judge. Nil means "not configured" (off).
	Judge *JudgeConfig `json:"judge,omitempty"`
	// SkippedProjects are the project keys angry-bear leaves alone.
	SkippedProjects []string `json:"skipped_projects,omitempty"`
	// JudgeContext are, per project key, the repo-relative files the root
	// judge reads after AGENTS.md and CLAUDE.md.
	JudgeContext map[string][]string `json:"judge_context,omitempty"`
}

// JudgeConfig configures the commit judge. Every zero field takes its default
// (see internal/judge). A project-level value overrides the global one field
// by field.
type JudgeConfig struct {
	// Enabled turns the judge on. Nil and false both mean off.
	Enabled *bool `json:"enabled,omitempty"`
	// CheckerModel is the model of each checker session, the ID of one of
	// JudgeModels (default "claude-opus-5-5").
	CheckerModel string `json:"checker_model,omitempty"`
	// ParentModel is the model of the parent judge (default "claude-opus-5-5").
	ParentModel string `json:"parent_model,omitempty"`
	// CheckerEffort is the effort level of each checker session, one of
	// JudgeEfforts (default "medium").
	CheckerEffort string `json:"checker_effort,omitempty"`
	// ParentEffort is the effort level of the parent judge (default "medium").
	ParentEffort string `json:"parent_effort,omitempty"`
	// MaxCheckers is the most checkers one push may plan (default 12).
	MaxCheckers int `json:"max_checkers,omitempty"`
	// MaxUSD is the most one push may be estimated to cost (default 4).
	MaxUSD float64 `json:"max_usd,omitempty"`
	// Concurrency is how many checkers run at once (default 6).
	Concurrency int `json:"concurrency,omitempty"`
	// MergeUnderLines: a skill whose files change at most this many lines is
	// one checker of all its aspects (default 200).
	MergeUnderLines int `json:"merge_under_lines,omitempty"`
	// MaxDiffBytes is the most diff one checker reads (default 1500000).
	MaxDiffBytes int `json:"max_diff_bytes,omitempty"`
	// TimeoutMinutes bounds one session and the lock's life (default 15).
	TimeoutMinutes int `json:"timeout_minutes,omitempty"`
	// SeverityPolicy replaces the default severity policy text.
	SeverityPolicy string `json:"severity_policy,omitempty"`
	// StateDir is where the judge keeps its state (default ~/.angry-bear/judge).
	StateDir string `json:"state_dir,omitempty"`
	// SkillMap lists which skill covers which paths. Empty: the repository's
	// Edit and Write rules are the map.
	SkillMap []JudgeSkillPath `json:"skill_map,omitempty"`
	// SkillDirs are where SKILL.md files are looked up (default: skill_paths
	// and ~/.claude/skills).
	SkillDirs []string `json:"skill_dirs,omitempty"`
	// IgnoreSkills are skills never judged (process skills, for example).
	IgnoreSkills []string `json:"ignore_skills,omitempty"`
	// PlanPaths are globs of plan and spec files (default none).
	PlanPaths []string `json:"plan_paths,omitempty"`
	// PlanSkills are skills that judge every plan file.
	PlanSkills []string `json:"plan_skills,omitempty"`
	// RequirePlan makes the parent refuse code that no plan task covers.
	RequirePlan *bool `json:"require_plan,omitempty"`
	// ClaudeBin is the claude CLI to run (default "claude" on the PATH).
	ClaudeBin string `json:"claude_bin,omitempty"`
}

// JudgeModel is a model the judge may run, by its claude CLI ID.
type JudgeModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// SessionUSD is what one judge session on the model is assumed to cost
	// until the log holds sessions of it.
	SessionUSD float64 `json:"session_usd"`
}

// JudgeModels are the only models the judge runs; the console offers them.
var JudgeModels = []JudgeModel{
	{ID: "claude-opus-5-5", Name: "Opus 5.5", SessionUSD: 0.45},
	{ID: "claude-sonnet-5-5", Name: "Sonnet 5.5", SessionUSD: 0.17},
	{ID: "claude-haiku-5-5", Name: "Haiku 5.5", SessionUSD: 0.17},
	{ID: "claude-fable-5-2", Name: "Fable 5.2", SessionUSD: 0.45},
}

// FindJudgeModel is the judge model with the given claude CLI ID.
func FindJudgeModel(id string) (JudgeModel, bool) {
	i := slices.IndexFunc(JudgeModels, func(m JudgeModel) bool { return m.ID == id })
	if i < 0 {
		return JudgeModel{}, false
	}
	return JudgeModels[i], true
}

// JudgeEfforts are the effort levels the claude CLI's --effort accepts.
var JudgeEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// ValidateJudge rejects a judge config whose model is not one of JudgeModels
// or whose effort is not one of JudgeEfforts. An empty value takes its default.
func ValidateJudge(c *JudgeConfig) error {
	if c == nil {
		return nil
	}
	modelIDs := make([]string, len(JudgeModels))
	for i, m := range JudgeModels {
		modelIDs[i] = m.ID
	}
	for _, f := range []struct {
		key, value string
		allowed    []string
	}{
		{"checker_model", c.CheckerModel, modelIDs},
		{"parent_model", c.ParentModel, modelIDs},
		{"checker_effort", c.CheckerEffort, JudgeEfforts},
		{"parent_effort", c.ParentEffort, JudgeEfforts},
	} {
		if f.value != "" && !slices.Contains(f.allowed, f.value) {
			return fmt.Errorf("judge.%s is %q; it must be one of %s", f.key, f.value, strings.Join(f.allowed, ", "))
		}
	}
	return nil
}

// JudgeSkillPath maps a path glob to the skill that covers it.
type JudgeSkillPath struct {
	Path  string `json:"path"`
	Skill string `json:"skill"`
}

// MergeJudge returns base with every non-zero field of over applied. Either
// may be nil.
func MergeJudge(base, over *JudgeConfig) *JudgeConfig {
	if over == nil {
		return base
	}
	if base == nil {
		c := *over
		return &c
	}
	m := *base
	if over.Enabled != nil {
		m.Enabled = over.Enabled
	}
	if over.RequirePlan != nil {
		m.RequirePlan = over.RequirePlan
	}
	setString(&m.CheckerModel, over.CheckerModel)
	setString(&m.ParentModel, over.ParentModel)
	setString(&m.CheckerEffort, over.CheckerEffort)
	setString(&m.ParentEffort, over.ParentEffort)
	setString(&m.SeverityPolicy, over.SeverityPolicy)
	setString(&m.StateDir, over.StateDir)
	setString(&m.ClaudeBin, over.ClaudeBin)
	setInt(&m.MaxCheckers, over.MaxCheckers)
	setInt(&m.Concurrency, over.Concurrency)
	setInt(&m.MergeUnderLines, over.MergeUnderLines)
	setInt(&m.MaxDiffBytes, over.MaxDiffBytes)
	setInt(&m.TimeoutMinutes, over.TimeoutMinutes)
	if over.MaxUSD > 0 {
		m.MaxUSD = over.MaxUSD
	}
	if len(over.SkillMap) > 0 {
		m.SkillMap = over.SkillMap
	}
	if len(over.SkillDirs) > 0 {
		m.SkillDirs = over.SkillDirs
	}
	if len(over.IgnoreSkills) > 0 {
		m.IgnoreSkills = over.IgnoreSkills
	}
	if len(over.PlanPaths) > 0 {
		m.PlanPaths = over.PlanPaths
	}
	if len(over.PlanSkills) > 0 {
		m.PlanSkills = over.PlanSkills
	}
	return &m
}

func setString(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}

func setInt(dst *int, v int) {
	if v > 0 {
		*dst = v
	}
}

// RuleSource indicates where a rule was loaded from.
const (
	// SourceRepo means the rule is from the project's .angry-bear/ directory (committed to git).
	SourceRepo = "repo"
	// SourceMachine means the rule is from ~/.angry-bear/repos/{hash}/ (local to this machine).
	SourceMachine = "machine"
)

// MatchedRule is a Rule paired with its origin.
type MatchedRule struct {
	Rule   Rule
	Source string // SourceRepo or SourceMachine
}

// DeduplicateRules removes exact duplicate rules from a config, preserving order.
func DeduplicateRules(cfg *Config) {
	seen := make(map[Rule]bool)
	var unique []Rule
	for _, r := range cfg.Tools {
		if !seen[r] {
			seen[r] = true
			unique = append(unique, r)
		}
	}
	cfg.Tools = unique
}

// BlockResult represents the outcome of an enforcement check.
type BlockResult struct {
	Blocked bool
	Reason  string
	Missing []string
}
