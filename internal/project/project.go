// Package project keeps a registry of the repositories angry-bear hooks have
// run in, one project.json per repository under ~/.angry-bear/repos.
package project

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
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
	// RootHook is the time of the latest hook per root.
	RootHook map[string]time.Time `json:"root_hook,omitempty"`
}

// KeyOf returns the remote slug of root, or its cleaned path without a remote.
func KeyOf(root string) string {
	return KeyFrom(root, engine.ResolveRepoIdentity(root))
}

// KeyFrom is KeyOf for a root whose identity is already resolved (nil when it
// has no remote).
func KeyFrom(root string, identity *engine.RepoIdentity) string {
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

// refreshEvery is how stale a recorded hook time may get before a hook
// rewrites it. Every rewrite wakes the console, so a hook on every tool call
// must not write; the console's live window is far longer.
const refreshEvery = time.Minute

// Record notes that agent ran a hook in root, a checkout of the project key,
// at the given time. It writes only when something worth showing changed: a
// new root, a root that no longer exists, or a hook time over a minute stale.
func Record(home, key, root, agent string, at time.Time) error {
	dir := dirOf(home, key)
	path := filepath.Join(dir, FileName)

	p := Project{Key: key, Name: NameOf(key)}
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &p); err != nil {
			slog.Warn("replacing unreadable project file", "path", path, "error", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	if !update(&p, root, agent, at) {
		return nil
	}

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
	closeErr := tmp.Close()
	if err == nil {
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

// update applies one hook to p and reports whether p changed enough to write.
func update(p *Project, root, agent string, at time.Time) bool {
	changed := false
	kept := p.Roots[:0]
	for _, r := range p.Roots {
		if r == root || !isGone(r) {
			kept = append(kept, r)
			continue
		}
		delete(p.RootHook, r)
		changed = true
	}
	p.Roots = kept
	if !slices.Contains(p.Roots, root) {
		p.Roots = append(p.Roots, root)
		changed = true
	}
	if p.LastHook == nil {
		p.LastHook = map[string]time.Time{}
	}
	if p.RootHook == nil {
		p.RootHook = map[string]time.Time{}
	}
	if at.Sub(p.LastHook[agent]) >= refreshEvery {
		p.LastHook[agent] = at
		changed = true
	}
	if at.Sub(p.RootHook[root]) >= refreshEvery {
		p.RootHook[root] = at
		changed = true
	}
	return changed
}

// isGone reports whether path no longer exists. Any other stat error (a
// permission error, an unmounted volume) keeps the root.
func isGone(path string) bool {
	_, err := os.Stat(path)
	return errors.Is(err, os.ErrNotExist)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// NameOf is the display name of a project key: a path key's folder name.
func NameOf(key string) string {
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

// ExistingRoot returns the existing root of p that ran the latest hook. Roots
// recorded without a hook time rank below the others, in recorded order.
func ExistingRoot(p Project) (string, bool) {
	best := ""
	var bestAt time.Time
	for _, root := range p.Roots {
		if !isDir(root) {
			continue
		}
		at := p.RootHook[root]
		if best == "" || at.After(bestAt) {
			best, bestAt = root, at
		}
	}
	return best, best != ""
}
