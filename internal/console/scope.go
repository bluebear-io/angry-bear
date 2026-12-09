package console

import (
	"fmt"
	"path/filepath"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/project"
)

// scope resolves events and judge runs to project keys for one request.
type scope struct {
	f       filter
	keys    map[string]string // events.log project name -> project key
	skipped map[string]bool
	topKeys map[string]string
}

func (s *Server) newScope(f filter) (*scope, error) {
	list, err := project.List(s.opts.Home)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	cfg, err := engine.LoadGlobalDefaults()
	if err != nil {
		return nil, fmt.Errorf("loading global config: %w", err)
	}
	sc := &scope{f: f, keys: map[string]string{}, skipped: map[string]bool{}, topKeys: map[string]string{}}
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

// runKey is the project key of a judge run's top-level directory.
func (sc *scope) runKey(top string) string {
	if key, ok := sc.topKeys[top]; ok {
		return key
	}
	key := project.KeyOf(top)
	sc.topKeys[top] = key
	return key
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

func (sc *scope) matchRunProject(key string) bool {
	return sc.f.matchProject(key, sc.skipped[key])
}
