package adapter

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeCask lays out a Homebrew-style install: a versioned binary and a
// stable symlink to it on PATH.
func writeCask(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	versioned := filepath.Join(dir, "Caskroom", "angry-bear", "0.15.0", "angry-bear")
	link := filepath.Join(dir, "bin", "angry-bear")
	for _, d := range []string{filepath.Dir(versioned), filepath.Dir(link)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("creating %s: %v", d, err)
		}
	}
	if err := os.WriteFile(versioned, []byte("bin"), 0o755); err != nil {
		t.Fatalf("writing binary: %v", err)
	}
	if err := os.Symlink(versioned, link); err != nil {
		t.Fatalf("linking binary: %v", err)
	}
	return versioned, link
}

func TestStableBinaryPath(t *testing.T) {
	versioned, link := writeCask(t)
	other := filepath.Join(t.TempDir(), "angry-bear")
	if err := os.WriteFile(other, []byte("other"), 0o755); err != nil {
		t.Fatalf("writing other binary: %v", err)
	}
	found := func(path string) func(string) (string, error) {
		return func(string) (string, error) { return path, nil }
	}
	missing := func(string) (string, error) { return "", errors.New("not found") }

	tests := []struct {
		name     string
		exe      string
		lookPath func(string) (string, error)
		want     string
	}{
		{"versioned binary keeps the PATH link that survives upgrades", versioned, found(link), link},
		{"started through the link keeps the link", link, found(link), link},
		{"PATH has a different angry-bear", versioned, found(other), versioned},
		{"angry-bear is not on PATH", versioned, missing, versioned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StableBinaryPath(tt.exe, tt.lookPath)
			if got != tt.want {
				t.Errorf("StableBinaryPath(%s) = %s, want %s", tt.exe, got, tt.want)
			}
		})
	}
}

func TestClaudeInstallHookReplacesHookWhoseBinaryIsGone(t *testing.T) {
	home := t.TempDir()
	claudeDir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatalf("creating .claude: %v", err)
	}
	gone := filepath.Join(home, "Caskroom", "angry-bear", "0.13.1", "angry-bear")
	settings := `{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"` + gone + ` hook claude"}]}]}}`
	settingsPath := filepath.Join(claudeDir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(settings), 0o644); err != nil {
		t.Fatalf("writing settings: %v", err)
	}
	_, link := writeCask(t)

	a := &ClaudeAdapter{HomeDir: home, BinaryPath: link}
	if err := a.InstallHook(home); err != nil {
		t.Fatalf("InstallHook: %v", err)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("reading settings: %v", err)
	}
	got := string(data)
	if strings.Contains(got, gone) {
		t.Errorf("settings still run the deleted binary %s:\n%s", gone, got)
	}
	if n := strings.Count(got, "angry-bear hook claude"); n != 1 {
		t.Errorf("got %d angry-bear hooks, want 1:\n%s", n, got)
	}
	if !strings.Contains(got, link+" hook claude") {
		t.Errorf("settings do not run %s:\n%s", link, got)
	}
}

func TestHookInstalled(t *testing.T) {
	_, link := writeCask(t)
	gone := filepath.Join(t.TempDir(), "0.13.1", "angry-bear")
	config := func(command string) []byte {
		return []byte(`{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"` + command + `"}]}]}}`)
	}
	tests := []struct {
		name   string
		config []byte
		want   bool
	}{
		{"hook runs an existing binary", config(link + " hook claude"), true},
		{"hook runs angry-bear from PATH", config("angry-bear hook cursor"), true},
		{"hook runs a deleted binary", config(gone + " hook claude"), false},
		{"no angry-bear hook", config("other-hook.sh"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HookInstalled(tt.config)
			if got != tt.want {
				t.Errorf("HookInstalled(%s) = %v, want %v", tt.config, got, tt.want)
			}
		})
	}
}

func TestClaudeInstallHookReplacesHookOnVersionedHomebrewFile(t *testing.T) {
	home := t.TempDir()
	claudeDir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatalf("creating .claude: %v", err)
	}
	versioned, link := writeCask(t)
	settings := `{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"` + versioned + ` hook claude"}]}]}}`
	settingsPath := filepath.Join(claudeDir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(settings), 0o644); err != nil {
		t.Fatalf("writing settings: %v", err)
	}

	a := &ClaudeAdapter{HomeDir: home, BinaryPath: link}
	if err := a.InstallHook(home); err != nil {
		t.Fatalf("InstallHook: %v", err)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("reading settings: %v", err)
	}
	got := string(data)
	if strings.Contains(got, versioned) {
		t.Errorf("settings still run the versioned file %s, which the next upgrade deletes:\n%s", versioned, got)
	}
	if !strings.Contains(got, link+" hook claude") {
		t.Errorf("settings do not run %s:\n%s", link, got)
	}
}
