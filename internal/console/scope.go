package console

import (
	"fmt"
	"net/http"
	"path/filepath"
	"slices"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
)

// scope resolves events and judge runs to project keys for one request.
type scope struct {
	f       filter
	list    []project.Project
	keys    map[string]string // events.log project name -> project key
	skipped map[string]bool
	topKeys map[string]string
}

func (s *Server) newScope(f filter) (*scope, error) {
	list, err := project.List(s.opts.Home)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	cfg, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		return nil, fmt.Errorf("loading global config: %w", err)
	}
	sc := &scope{f: f, list: list, keys: map[string]string{}, skipped: map[string]bool{}, topKeys: map[string]string{}}
	for _, p := range list {
		sc.keys[p.Key] = p.Key
		// Hooks log a repository without a remote by its folder name.
		if filepath.IsAbs(p.Key) {
			sc.keys[p.Name] = p.Key
		}
		sc.skipped[p.Key] = engine.IsSkipped(cfg, p.Key)
	}
	return sc, nil
}

// eventKey is the project key of an events.log project name; a name no
// detected project owns is its own key.
func (sc *scope) eventKey(name string) string {
	if key, ok := sc.keys[name]; ok {
		return key
	}
	return name
}

// runKey is the project key of a judge run. A run recorded before runs named
// their project is placed by its top: first among the checkouts the registry
// lists, since a removed worktree has no remote left to read.
func (sc *scope) runKey(m judge.RunMeta) string {
	if m.Project != "" {
		return m.Project
	}
	if key, ok := sc.topKeys[m.Top]; ok {
		return key
	}
	key := ""
	for _, p := range sc.list {
		if slices.Contains(p.Roots, m.Top) {
			key = p.Key
			break
		}
	}
	if key == "" {
		key = project.KeyOf(m.Top)
	}
	sc.topKeys[m.Top] = key
	return key
}

// runName is the display name of a run's project key.
func (sc *scope) runName(key string) string {
	for _, p := range sc.list {
		if p.Key == key {
			return p.Name
		}
	}
	return project.NameOf(key)
}

func (sc *scope) matchEvent(e events.Event) bool {
	key := sc.eventKey(e.Project)
	if !sc.f.matchProject(key, sc.skipped[key]) {
		return false
	}
	if len(sc.f.agents) > 0 && !sc.f.agents[e.Agent] {
		return false
	}
	return !e.At.Before(sc.f.since)
}

func (sc *scope) selects(key string) bool {
	return sc.f.matchProject(key, sc.skipped[key])
}

type checkout struct {
	key, name, root string
}

// selectedCheckouts is the first existing root of every non-skipped project f
// selects, by project name. A project with no checkout left is left out.
func (s *Server) selectedCheckouts(f filter) ([]checkout, error) {
	sc, err := s.newScope(f)
	if err != nil {
		return nil, err
	}
	var out []checkout
	for _, p := range sc.list {
		if !sc.selects(p.Key) {
			continue
		}
		root, ok := project.ExistingRoot(p)
		if !ok {
			continue
		}
		out = append(out, checkout{key: p.Key, name: p.Name, root: root})
	}
	return out, nil
}

// lookupProject answers 400 unless key is a detected, non-skipped project.
func (s *Server) lookupProject(w http.ResponseWriter, key string) (project.Project, bool) {
	if key == "" {
		writeError(w, http.StatusBadRequest, "project is required")
		return project.Project{}, false
	}
	sc, err := s.newScope(filter{})
	if err != nil {
		serverError(w, "listing projects", err)
		return project.Project{}, false
	}
	for _, p := range sc.list {
		if p.Key != key {
			continue
		}
		if sc.skipped[key] {
			writeError(w, http.StatusBadRequest, "project is skipped")
			return project.Project{}, false
		}
		return p, true
	}
	writeError(w, http.StatusBadRequest, "unknown project")
	return project.Project{}, false
}

// requireProject is lookupProject that also answers 400 unless the project
// has a checkout on this machine, and returns that checkout.
func (s *Server) requireProject(w http.ResponseWriter, key string) (string, bool) {
	p, ok := s.lookupProject(w, key)
	if !ok {
		return "", false
	}
	root, ok := project.ExistingRoot(p)
	if !ok {
		writeError(w, http.StatusBadRequest, "project has no checkout on this machine")
		return "", false
	}
	return root, true
}
