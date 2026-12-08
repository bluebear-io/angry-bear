package judge

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// Aspect is one part of a skill a checker judges.
type Aspect struct {
	Skill string `json:"skill"`
	Name  string `json:"name"`
	Text  string `json:"text"`
}

// SkillSplit is a skill split for the judge: its principles (for the parent)
// and its aspects (one checker each).
type SkillSplit struct {
	Principles string   `json:"principles"`
	Aspects    []Aspect `json:"aspects"`
}

var (
	frontMatterRe = regexp.MustCompile(`^---\r?\n(?s:.*?)\r?\n---\r?\n`)
	headingRe     = regexp.MustCompile(`^(##|###) (.+?)\s*$`)
	fenceRe       = regexp.MustCompile("^\\s*```")
	principlesRe  = regexp.MustCompile(`(?i)^principles$`)
)

// AspectsOf splits a skill's text: its `## Principles` part, and one aspect per
// `###` section and per `##` part with text of its own outside any `###`. A
// skill with no `##` heading is one aspect named after it. Headings inside a
// code fence are text.
func AspectsOf(skill, text string) SkillSplit {
	body := frontMatterRe.ReplaceAllString(text, "")
	type part struct {
		level   int
		heading string
		lines   []string
	}
	var parts []part
	current := part{}
	fenced := false
	hasH2 := false
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if fenceRe.MatchString(line) {
			fenced = !fenced
		}
		var m []string
		if !fenced {
			m = headingRe.FindStringSubmatch(line)
		}
		if m != nil {
			parts = append(parts, current)
			current = part{level: len(m[1]), heading: m[2], lines: []string{line}}
			if current.level == 2 {
				hasH2 = true
			}
			continue
		}
		current.lines = append(current.lines, line)
	}
	parts = append(parts, current)
	if !hasH2 {
		return SkillSplit{Aspects: []Aspect{{Skill: skill, Name: skill, Text: strings.TrimSpace(body)}}}
	}
	var out SkillSplit
	parent := ""
	for _, p := range parts {
		own := strings.TrimSpace(strings.Join(p.lines, "\n"))
		switch p.level {
		case 2:
			parent = p.heading
			if principlesRe.MatchString(p.heading) {
				out.Principles = own
			} else if strings.TrimSpace(strings.Join(p.lines[1:], "\n")) != "" {
				out.Aspects = append(out.Aspects, Aspect{Skill: skill, Name: skill + ": " + p.heading, Text: own})
			}
		case 3:
			if !principlesRe.MatchString(parent) {
				out.Aspects = append(out.Aspects, Aspect{Skill: skill, Name: skill + ": " + p.heading, Text: own})
			}
		}
	}
	return out
}

// SkillMap maps repository paths to skills.
type SkillMap struct {
	entries   []engine.JudgeSkillPath
	planPaths []string
	// planSkills judge every plan file.
	planSkills []string
}

// matchGlob reports whether path matches a skill map glob.
func matchGlob(glob, path string) bool {
	if glob == "" || glob == "*" || glob == "**" {
		return true
	}
	ok, err := engine.MatchPath(engine.NormalizeGlob(glob), path)
	return err == nil && ok
}

// NewSkillMap builds the skill map: settings' explicit map when it has one,
// else rules' Edit and Write rules with a path. Ignored skills are left out.
// It returns nil when no skill covers any path.
func NewSkillMap(s Settings, rules []engine.MatchedRule) *SkillMap {
	ignore := map[string]bool{}
	for _, sk := range s.IgnoreSkills {
		ignore[sk] = true
	}
	entries := s.SkillMap
	if len(entries) == 0 {
		for _, r := range rules {
			if r.Rule.Command != "" || r.Rule.Path == "" || r.Rule.Skill == "" {
				continue
			}
			switch r.Rule.Tool {
			case "Edit", "Write", "MultiEdit", "*", "":
				entries = append(entries, engine.JudgeSkillPath{Path: r.Rule.Path, Skill: r.Rule.Skill})
			}
		}
	}
	m := &SkillMap{planPaths: s.PlanPaths, planSkills: s.PlanSkills}
	for _, e := range entries {
		if !ignore[e.Skill] {
			m.entries = append(m.entries, e)
		}
	}
	if len(m.entries) == 0 && len(m.planSkills) == 0 {
		return nil
	}
	return m
}

// IsPlan reports whether path is a plan or spec file.
func (m *SkillMap) IsPlan(path string) bool {
	for _, g := range m.planPaths {
		if matchGlob(g, path) {
			return true
		}
	}
	return false
}

func (m *SkillMap) codeSkills(path string) []string {
	var out []string
	for _, e := range m.entries {
		if matchGlob(e.Path, path) {
			out = append(out, e.Skill)
		}
	}
	return out
}

// SkillsOf returns the skills a changed file falls under. A code file: the
// map's skills of its path. A plan (planText is its text): its path's skills,
// the plan skills, and a code skill only for a path the plan itself names.
func (m *SkillMap) SkillsOf(path, planText string) []string {
	skills := m.codeSkills(path)
	if m.IsPlan(path) {
		skills = append(skills, m.planSkills...)
		for _, p := range NamedPaths(planText) {
			skills = append(skills, m.codeSkills(SamplePath(p))...)
		}
	}
	return uniqueSorted(skills)
}

var (
	backtickRe = regexp.MustCompile("`([^`\\n]+)`")
	pathCharRe = regexp.MustCompile(`^[\w.@~*{},\-/]+$`)
	extRe      = regexp.MustCompile(`\.[A-Za-z][A-Za-z0-9]*$`)
	lineSufRe  = regexp.MustCompile(`:\d+(?:-\d+)?$`)
	braceRe    = regexp.MustCompile(`\{([^,}]*)[^}]*\}`)
)

// NamedPaths returns the repository paths and globs a plan names in
// backticks, as written; words and code are left out.
func NamedPaths(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range backtickRe.FindAllStringSubmatch(text, -1) {
		p := lineSufRe.ReplaceAllString(strings.TrimPrefix(strings.TrimSpace(m[1]), "./"), "")
		if !pathCharRe.MatchString(p) {
			continue
		}
		if !strings.Contains(p, "/") && !extRe.MatchString(p) {
			continue
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// SamplePath is a path a glob names (`web/**` -> `web/x/x`), so it maps
// through the skill map as a file there would.
func SamplePath(glob string) string {
	p := braceRe.ReplaceAllString(glob, "$1")
	p = strings.ReplaceAll(p, "**", "x/x")
	return strings.ReplaceAll(p, "*", "x")
}

// SkillFile returns the SKILL.md of skill in the first of dirs that has it,
// or "".
func SkillFile(skill string, dirs []string) string {
	for _, d := range dirs {
		f := filepath.Join(d, skill, "SKILL.md")
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return ""
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
