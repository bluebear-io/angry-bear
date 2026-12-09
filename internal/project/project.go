// Package project keeps a registry of the repositories angry-bear hooks have
// run in, one project.json per repository under ~/.angry-bear/repos.
package project

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// FileName is the registry file of one project.
const FileName = "project.json"

// Project is one repository, identified by its remote slug or, without a
// remote, by its path.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Roots are the checkouts (clones, worktrees) hooks have run in.
	Roots []string `json:"roots"`
	// LastHook is the time of the latest hook per agent.
	LastHook map[string]time.Time `json:"last_hook"`
}

// KeyOf returns the remote slug of root, or its cleaned path without a remote.
func KeyOf(root string) string {
	identity := engine.ResolveRepoIdentity(root)
	if identity != nil {
		return identity.Slug
	}
	return filepath.Clean(root)
}

// dirOf returns the registry directory of a project. A slug key maps to the
// directory hooks already create for the repository.
func dirOf(home, key string) string {
	if !filepath.IsAbs(key) {
		return engine.RepoConfigDir(home, &engine.RepoIdentity{Slug: key, Hash: engine.ShortHash(key)})
	}
	sum := sha256.Sum256([]byte(key))
	name := fmt.Sprintf("path-%x-%s", sum[:4], filepath.Base(key))
	return filepath.Join(home, ".angry-bear", "repos", name)
}

// ConfigDir is the repo config directory whose config.json the hooks merge
// for project key. A path-keyed project (no remote) has none: the hooks apply
// no project settings to it.
func ConfigDir(home, key string) (string, bool) {
	if filepath.IsAbs(key) {
		return "", false
	}
	return dirOf(home, key), true
}

// Record notes that agent ran a hook in root at the given time.
func Record(home, root, agent string, at time.Time) error {
	key := KeyOf(root)
	dir := dirOf(home, key)
	path := filepath.Join(dir, FileName)

	p := Project{Key: key, Name: nameOf(key)}
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &p); err != nil {
			slog.Warn("replacing unreadable project file", "path", path, "error", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	if !slices.Contains(p.Roots, root) {
		p.Roots = append(p.Roots, root)
	}
	if p.LastHook == nil {
		p.LastHook = map[string]time.Time{}
	}
	p.LastHook[agent] = at

	out, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding project %s: %w", key, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	// The temp file lives in dir so the rename stays on one filesystem.
	tmp, err := os.CreateTemp(dir, "project-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file in %s: %w", dir, err)
	}
	_, err = tmp.Write(append(out, '\n'))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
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

func nameOf(key string) string {
	if filepath.IsAbs(key) {
		return filepath.Base(key)
	}
	return key
}

// List returns every recorded project sorted by name. A corrupt project file
// is logged and skipped.
func List(home string) ([]Project, error) {
	paths, err := filepath.Glob(filepath.Join(home, ".angry-bear", "repos", "*", FileName))
	if err != nil {
		return nil, fmt.Errorf("listing project files: %w", err)
	}
	var out []Project
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			slog.Warn("skipping unreadable project file", "path", path, "error", err)
			continue
		}
		var p Project
		if err := json.Unmarshal(data, &p); err != nil {
			slog.Warn("skipping corrupt project file", "path", path, "error", err)
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ExistingRoot returns the first root of p that is an existing directory.
func ExistingRoot(p Project) (string, bool) {
	for _, root := range p.Roots {
		info, err := os.Stat(root)
		if err == nil && info.IsDir() {
			return root, true
		}
	}
	return "", false
}
