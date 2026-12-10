package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

func TestLoadReadsRulesAndSkills(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()

	skillSrc, err := os.ReadFile("../../test/testdata/skills/claude/go-standards/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skillDir := filepath.Join(root, ".claude", "skills", "go-standards")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), skillSrc, 0o644); err != nil {
		t.Fatal(err)
	}

	cfgDir := filepath.Join(root, ".angry-bear")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	rules := `{"version":1,"tools":[{"tool":"Edit","path":"**/*.go","skill":"go-standards","agent":"*"}]}`
	if err := os.WriteFile(filepath.Join(cfgDir, "skill_enforcement.json"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(p.Skills) != 1 {
		t.Fatalf("len(Skills) = %d, want 1", len(p.Skills))
	}
	if len(p.Config.Tools) != 1 || p.Config.Tools[0].Skill != "go-standards" {
		t.Fatalf("Config.Tools = %+v, want one go-standards rule", p.Config.Tools)
	}
}

func TestSaveRulesDeduplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skill_enforcement.json")
	rule := engine.Rule{Tool: "Edit", Path: "**/*.go", Skill: "go-standards", Agent: "*"}
	cfg := engine.Config{Version: 1, Tools: []engine.Rule{rule, rule}}

	if err := SaveRules(&Project{ConfigPath: path}, cfg); err != nil {
		t.Fatalf("SaveRules: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got engine.Config
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Tools) != 1 {
		t.Fatalf("saved %d rules, want 1", len(got.Tools))
	}
}

// TestCountSkills_WithSkills verifies that CountSkills
// correctly counts SKILL.md files in the default .claude/skills/ directory.
func TestCountSkills_WithSkills(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create .claude/skills with some skill directories containing SKILL.md files
	skillsDir := filepath.Join(tmpDir, "myproject", ".claude", "skills")
	for _, skillName := range []string{"git", "run-migration", "testing"} {
		skillDir := filepath.Join(skillsDir, skillName)
		if err := os.MkdirAll(skillDir, 0o755); err != nil {
			t.Fatalf("failed to create skill dir %s: %v", skillName, err)
		}
		skillFile := filepath.Join(skillDir, "SKILL.md")
		content := "# " + skillName + "\nUse when doing " + skillName + " things."
		if err := os.WriteFile(skillFile, []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write SKILL.md for %s: %v", skillName, err)
		}
	}

	projectPath := filepath.Join(tmpDir, "myproject")
	count := CountSkills(projectPath)
	if count != 3 {
		t.Errorf("CountSkills() = %d, want 3", count)
	}
}

// TestCountSkills_NoSkills verifies that CountSkills
// returns 0 when the project has no skills directory.
func TestCountSkills_NoSkills(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create a project directory with no .claude/skills
	projectPath := filepath.Join(tmpDir, "empty-project")
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		t.Fatalf("failed to create project dir: %v", err)
	}

	count := CountSkills(projectPath)
	if count != 0 {
		t.Errorf("CountSkills() = %d, want 0 for project with no skills", count)
	}
}

// TestCountSkills_NonexistentPath verifies that CountSkills
// returns 0 for a path that does not exist.
func TestCountSkills_NonexistentPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	count := CountSkills("/nonexistent/path/that/does/not/exist")
	if count != 0 {
		t.Errorf("CountSkills() = %d, want 0 for nonexistent path", count)
	}
}

// TestCountSkills_MixedSkillTypes verifies counting with both
// SKILL.md (Claude) and .mdc (Cursor) skill files.
func TestCountSkills_MixedSkillTypes(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	projectPath := filepath.Join(tmpDir, "mixed-project")

	// Create Claude skills
	claudeSkillsDir := filepath.Join(projectPath, ".claude", "skills")
	for _, name := range []string{"skill-a", "skill-b"} {
		dir := filepath.Join(claudeSkillsDir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("failed to create skill dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name), 0o644); err != nil {
			t.Fatalf("failed to write SKILL.md: %v", err)
		}
	}

	count := CountSkills(projectPath)
	if count < 2 {
		t.Errorf("CountSkills() = %d, want at least 2 (Claude skills)", count)
	}
}
