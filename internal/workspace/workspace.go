// Package workspace loads and saves one project's enforcement state. The TUI
// and the console share it so both see and write the same files.
package workspace

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/bluebear-io/angry-bear/internal/adapter"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/scanner"
	"github.com/bluebear-io/angry-bear/internal/state"
)

// Project is everything the TUI and the console show for one project root.
type Project struct {
	Root          string
	Name          string
	ConfigPath    string // where SaveRules writes (machine level)
	RepoConfigDir string // empty when the repo has no resolvable identity
	StateDir      string
	Config        engine.Config
	RuleSources   []string // engine.SourceRepo or engine.SourceMachine, parallel to Config.Tools
	Global        *engine.GlobalConfig
	Skills        []scanner.Skill
	Loaded        map[string]*state.SkillStatus
	Paths         []string // other local checkouts of the same repo; set by the caller
}

// Projects lists the machine's projects that have at least one skill.
func Projects() ([]adapter.MergedProject, error) {
	all, err := adapter.NewRegistry().ScanAllProjects()
	if err != nil {
		return nil, fmt.Errorf("scanning projects: %w", err)
	}
	var withSkills []adapter.MergedProject
	for _, p := range all {
		if CountSkills(p.Path) > 0 {
			withSkills = append(withSkills, p)
		}
	}
	return withSkills, nil
}

// CountSkills returns how many skills a project directory exposes, or 0 when
// its config or skill folders cannot be read.
func CountSkills(projectPath string) int {
	globalCfg, err := engine.LoadGlobalConfig(projectPath)
	if err != nil {
		return 0
	}
	skills, err := scanner.ScanSkills(skillPaths(globalCfg, projectPath))
	if err != nil {
		return 0
	}
	return len(skills)
}

// Skills scans the skills a checkout exposes under the settings g.
func Skills(root string, g *engine.GlobalConfig) ([]scanner.Skill, error) {
	skills, err := scanner.ScanSkills(skillPaths(g, root))
	if err != nil {
		return nil, fmt.Errorf("scanning skills of %s: %w", root, err)
	}
	return skills, nil
}

// Load reads a project's rules, global settings, skills and loaded-skill state.
func Load(root string) (*Project, error) {
	var repoConfigDir string
	if repo := engine.ResolveRepoIdentity(root); repo != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			slog.Warn("failed to get home directory for repo config", "error", err)
		} else {
			repoConfigDir = engine.RepoConfigDir(home, repo)
			if err := os.MkdirAll(repoConfigDir, 0o755); err != nil {
				slog.Warn("failed to create repo config directory", "path", repoConfigDir, "error", err)
			}
		}
	}

	rules, err := engine.LoadMergedConfig(root, repoConfigDir)
	if err != nil {
		return nil, fmt.Errorf("loading enforcement config: %w", err)
	}
	cfg := engine.Config{Version: 1}
	var sources []string
	for _, mr := range rules {
		cfg.Tools = append(cfg.Tools, mr.Rule)
		sources = append(sources, mr.Source)
	}

	configPath := filepath.Join(root, ".angry-bear", "skill_enforcement.json")
	if repoConfigDir != "" {
		configPath = filepath.Join(repoConfigDir, "skill_enforcement.json")
	}

	global, err := engine.LoadGlobalConfig(root)
	if err != nil {
		return nil, fmt.Errorf("loading global config: %w", err)
	}
	skills, err := scanner.ScanSkills(skillPaths(global, root))
	if err != nil {
		return nil, fmt.Errorf("scanning skills: %w", err)
	}

	stateDir := engine.ResolveStateDir(root)
	return &Project{
		Root:          root,
		Name:          filepath.Base(root),
		ConfigPath:    configPath,
		RepoConfigDir: repoConfigDir,
		StateDir:      stateDir,
		Config:        cfg,
		RuleSources:   sources,
		Global:        global,
		Skills:        skills,
		Loaded:        state.CollectLoadedSkills(stateDir),
	}, nil
}

// SaveRules writes cfg to the project's config path as indented JSON, dropping
// duplicate rules first.
func SaveRules(p *Project, cfg engine.Config) error {
	engine.DeduplicateRules(&cfg)
	return writeJSON(p.ConfigPath, cfg)
}

// Rule destinations for SaveRulesTo.
const (
	DestRepo    = "repo"    // <root>/.angry-bear/skill_enforcement.json, shared via git
	DestMachine = "machine" // the project's ConfigPath, local only
)

// SaveRulesTo writes cfg to the repo or machine rules file, dropping duplicate
// rules first.
func SaveRulesTo(p *Project, cfg engine.Config, destination string) error {
	switch destination {
	case DestRepo:
		engine.DeduplicateRules(&cfg)
		return writeJSON(filepath.Join(p.Root, ".angry-bear", "skill_enforcement.json"), cfg)
	case DestMachine:
		return SaveRules(p, cfg)
	}
	return fmt.Errorf("unknown rules destination %q", destination)
}

// SaveSettings writes the global settings. level "global" writes
// ~/.angry-bear/config.json; "project" writes config.json next to the project's
// enforcement config.
func SaveSettings(p *Project, g *engine.GlobalConfig, level string) error {
	var path string
	if level == "global" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("getting home dir: %w", err)
		}
		dir := filepath.Join(home, ".angry-bear")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating global config dir: %w", err)
		}
		path = filepath.Join(dir, "config.json")
	} else {
		path = filepath.Join(filepath.Dir(p.ConfigPath), "config.json")
	}
	return writeJSON(path, g)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func skillPaths(g *engine.GlobalConfig, root string) []string {
	var out []string
	for _, sp := range g.SkillPaths {
		if filepath.IsAbs(sp) {
			out = append(out, sp)
		} else {
			out = append(out, filepath.Join(root, sp))
		}
	}
	return out
}
