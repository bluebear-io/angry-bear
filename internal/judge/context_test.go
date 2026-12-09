package judge

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(dir, p)
		err := os.MkdirAll(filepath.Dir(full), 0o755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(full, []byte(body), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func contextPaths(files []ContextFile) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

func TestLoadContextReadsAgentsAndClaude(t *testing.T) {
	top := t.TempDir()
	writeFiles(t, top, map[string]string{"AGENTS.md": "agents rules", "CLAUDE.md": "claude rules", "docs/style.md": "style rules"})
	files, missing, err := LoadContext(top, []string{"docs/style.md"})
	if err != nil {
		t.Fatalf("LoadContext: %v", err)
	}
	want := []ContextFile{{Path: "AGENTS.md", Text: "agents rules"}, {Path: "CLAUDE.md", Text: "claude rules"}, {Path: "docs/style.md", Text: "style rules"}}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("got files %+v, want %+v", files, want)
	}
	if len(missing) != 0 {
		t.Errorf("got missing %v, want none", missing)
	}
}

func TestLoadContextDedupesSymlinkAndSameContent(t *testing.T) {
	top := t.TempDir()
	writeFiles(t, top, map[string]string{"AGENTS.md": "shared rules", "docs/copy.md": "shared rules", "docs/other.md": "other"})
	err := os.Symlink("AGENTS.md", filepath.Join(top, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, _, err := LoadContext(top, []string{"docs/copy.md", "AGENTS.md", "docs/other.md"})
	if err != nil {
		t.Fatalf("LoadContext: %v", err)
	}
	if got, want := contextPaths(files), []string{"AGENTS.md", "docs/other.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got paths %v, want %v", got, want)
	}
}

func TestLoadContextMissingPickIsReported(t *testing.T) {
	top := t.TempDir()
	writeFiles(t, top, map[string]string{"CLAUDE.md": "claude rules"})
	files, missing, err := LoadContext(top, []string{"docs/gone.md"})
	if err != nil {
		t.Fatalf("got err %v, want nil", err)
	}
	if !reflect.DeepEqual(missing, []string{"docs/gone.md"}) {
		t.Errorf("got missing %v, want [docs/gone.md]", missing)
	}
	if got, want := contextPaths(files), []string{"CLAUDE.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got paths %v, want %v", got, want)
	}
}

func TestLoadContextOverCapFails(t *testing.T) {
	top := t.TempDir()
	big := strings.Repeat("a", MaxContextBytes-100)
	writeFiles(t, top, map[string]string{"AGENTS.md": big, "docs/more.md": strings.Repeat("b", 200)})
	_, _, err := LoadContext(top, []string{"docs/more.md"})
	if err == nil {
		t.Fatal("got nil error, want the cap refused")
	}
	for _, want := range []string{"AGENTS.md", strconv.Itoa(len(big)), "docs/more.md", "200", "shorten one, or unpick one on the project page or in judge_context"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("got error %q, want it to name %q", err, want)
		}
	}
}

func TestLoadContextRejectsAPickOutsideTheRoot(t *testing.T) {
	top := t.TempDir()
	for _, bad := range []string{"../secret", "/etc/passwd"} {
		_, _, err := LoadContext(top, []string{bad})
		if err == nil {
			t.Errorf("got nil error for %q, want it rejected", bad)
		}
	}
}
