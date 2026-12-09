package judge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// MaxContextBytes is the most the root judge's context files may hold
// together; nothing is truncated past it.
const MaxContextBytes = 204800

// rootContextFiles are read from the repository root, each if present.
var rootContextFiles = []string{"AGENTS.md", "CLAUDE.md"}

// ContextFile is one instruction file the root judge reads.
type ContextFile struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

// LoadContext reads AGENTS.md, CLAUDE.md and then picks, in that order, from
// the checkout at top. A file read twice (a symlink to another, or the same
// text) is kept once; @file imports are not followed. missing are the picks
// absent from the checkout. Over MaxContextBytes in all is an error naming
// each file and its size.
func LoadContext(top string, picks []string) ([]ContextFile, []string, error) {
	realTop, err := filepath.EvalSymlinks(top)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving %s: %w", top, err)
	}
	var files []ContextFile
	var missing []string
	seenPath := map[string]bool{}
	seenText := map[string]bool{}
	add := func(rel string, picked bool) error {
		real, text, err := readContextFile(realTop, rel)
		if errors.Is(err, fs.ErrNotExist) {
			if picked {
				missing = append(missing, rel)
			}
			return nil
		}
		if err != nil {
			return err
		}
		if seenPath[real] || seenText[text] {
			return nil
		}
		seenPath[real], seenText[text] = true, true
		files = append(files, ContextFile{Path: rel, Text: text})
		return nil
	}
	for _, rel := range rootContextFiles {
		err := add(rel, false)
		if err != nil {
			return nil, nil, err
		}
	}
	for _, rel := range picks {
		err := engine.ValidateContextPath(rel)
		if err != nil {
			return nil, nil, fmt.Errorf("judge_context: %w", err)
		}
		err = add(rel, true)
		if err != nil {
			return nil, nil, err
		}
	}
	err = checkContextSize(files)
	if err != nil {
		return nil, nil, err
	}
	return files, missing, nil
}

// readContextFile returns the real path and text of rel under realTop; a
// file that resolves outside realTop, or is not a regular file, is an error.
func readContextFile(realTop, rel string) (string, string, error) {
	real, err := filepath.EvalSymlinks(filepath.Join(realTop, filepath.FromSlash(rel)))
	if err != nil {
		return "", "", fmt.Errorf("resolving context file %s: %w", rel, err)
	}
	inside, err := filepath.Rel(realTop, real)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("context file %s resolves outside the repository (%s)", rel, real)
	}
	info, err := os.Stat(real)
	if err != nil {
		return "", "", fmt.Errorf("reading context file %s: %w", rel, err)
	}
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("context file %s is not a file", rel)
	}
	data, err := os.ReadFile(real)
	if err != nil {
		return "", "", fmt.Errorf("reading context file %s: %w", rel, err)
	}
	return real, string(data), nil
}

func checkContextSize(files []ContextFile) error {
	total := 0
	sizes := make([]string, len(files))
	for i, f := range files {
		total += len(f.Text)
		sizes[i] = fmt.Sprintf("%s (%d bytes)", f.Path, len(f.Text))
	}
	if total <= MaxContextBytes {
		return nil
	}
	return fmt.Errorf(
		"the root judge's context files hold %d bytes, more than the %d-byte limit: %s; shorten one, or unpick one on the project page or in judge_context",
		total,
		MaxContextBytes,
		strings.Join(sizes, ", "),
	)
}
