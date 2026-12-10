package adapter

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// StableBinaryPath returns the path hook configs run angry-bear by: the
// angry-bear on PATH when it is the running binary, else exe. Package
// managers link a stable PATH entry to a versioned file they delete on
// upgrade (Homebrew: /opt/homebrew/bin -> Caskroom/<version>), so a config
// that names the resolved file stops working after the next upgrade.
func StableBinaryPath(exe string, lookPath func(string) (string, error)) string {
	onPath, err := lookPath("angry-bear")
	if err != nil {
		return exe
	}
	onPath, err = filepath.Abs(onPath)
	if err != nil {
		return exe
	}
	if !sameFile(onPath, exe) {
		return exe
	}
	return onPath
}

func sameFile(a, b string) bool {
	infoA, err := os.Stat(a)
	if err != nil {
		return false
	}
	infoB, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(infoA, infoB)
}

// binaryGone reports whether a hook command runs angry-bear by an absolute
// path that no longer exists, as after an upgrade removed that version.
func binaryGone(command string) bool {
	bin, _, _ := strings.Cut(command, " hook ")
	if !filepath.IsAbs(bin) {
		return false
	}
	_, err := os.Stat(bin)
	return os.IsNotExist(err)
}

// withoutGoneHooks drops the PreToolUse entries whose angry-bear hook runs a
// binary that is gone or that the next Homebrew upgrade deletes, so
// installing again repairs them.
func withoutGoneHooks(preToolUse []any) []any {
	var kept []any
	for _, entry := range preToolUse {
		if !runsGoneBinary(entry) {
			kept = append(kept, entry)
		}
	}
	return kept
}

func runsGoneBinary(entry any) bool {
	entryMap, ok := entry.(map[string]any)
	if !ok {
		return false
	}
	hooksList, ok := entryMap["hooks"].([]any)
	if !ok {
		return false
	}
	for _, hook := range hooksList {
		hookMap, ok := hook.(map[string]any)
		if !ok {
			continue
		}
		cmd, ok := hookMap["command"].(string)
		if ok && strings.Contains(cmd, "angry-bear hook") && (binaryGone(cmd) || versionedCask(cmd)) {
			return true
		}
	}
	return false
}

var hookCommand = regexp.MustCompile(`"command"\s*:\s*"([^"]*angry-bear hook [^"]*)"`)

// HookInstalled reports whether an agent config holds an angry-bear hook
// that can run: none of its hook commands names a deleted binary.
func HookInstalled(config []byte) bool {
	matches := hookCommand.FindAllSubmatch(config, -1)
	if len(matches) == 0 {
		return false
	}
	for _, m := range matches {
		if binaryGone(string(m[1])) {
			return false
		}
	}
	return true
}

// versionedCask reports whether a hook command runs the versioned file of a
// Homebrew cask (Caskroom/angry-bear/<version>/angry-bear), which Homebrew
// deletes on the next upgrade.
func versionedCask(command string) bool {
	bin, _, _ := strings.Cut(command, " hook ")
	return strings.Contains(filepath.ToSlash(bin), "/Caskroom/angry-bear/")
}
