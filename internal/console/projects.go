package console

import (
	"fmt"
	"net/http"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/bluebear-io/angry-bear/internal/workspace"
)

const liveWindow = 15 * time.Minute

var knownAgents = []string{"claude", "cursor"}

type detectedProjectDTO struct {
	Key        string               `json:"key"`
	Name       string               `json:"name"`
	Roots      []string             `json:"roots"`
	LastHookAt time.Time            `json:"last_hook_at"`
	Agents     map[string]time.Time `json:"agents"`
	SkillCount int                  `json:"skill_count"`
	Skipped    bool                 `json:"skipped"`
}

func (s *Server) projectDTOs() ([]detectedProjectDTO, error) {
	list, err := project.List(s.opts.Home)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	cfg, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		return nil, fmt.Errorf("loading global config: %w", err)
	}
	out := make([]detectedProjectDTO, 0, len(list))
	for _, p := range list {
		d := detectedProjectDTO{
			Key: p.Key, Name: p.Name, Roots: nonNil(p.Roots),
			Agents: map[string]time.Time{}, Skipped: engine.IsSkipped(cfg, p.Key),
		}
		for agent, at := range p.LastHook {
			d.Agents[agent] = at
			if at.After(d.LastHookAt) {
				d.LastHookAt = at
			}
		}
		if root, ok := project.ExistingRoot(p); ok {
			d.SkillCount = workspace.CountSkills(root)
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *Server) getProjects(w http.ResponseWriter, r *http.Request) {
	dtos, err := s.projectDTOs()
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	writeData(w, dtos)
}

func (s *Server) putSkip(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key     string `json:"key"`
		Skipped bool   `json:"skipped"`
	}
	if !decode(w, r, &body) {
		return
	}
	list, err := project.List(s.opts.Home)
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	known := false
	for _, p := range list {
		if p.Key == body.Key {
			known = true
			break
		}
	}
	if !known {
		writeError(w, http.StatusBadRequest, "unknown project key")
		return
	}
	s.editMu.Lock()
	err = engine.SetSkipped(s.opts.Home, body.Key, body.Skipped)
	s.editMu.Unlock()
	if err != nil {
		serverError(w, "saving skip list", err)
		return
	}
	dtos, err := s.projectDTOs()
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	s.invalidateProjects()
	writeData(w, dtos)
}

// invalidateProjects tells open streams to refetch projects; the skip list
// lives in config.json, which the stream does not watch.
func (s *Server) invalidateProjects() {
	s.hubMu.Lock()
	h := s.hub
	s.hubMu.Unlock()
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.send("projects", struct{}{})
}

type agentDTO struct {
	Agent      string    `json:"agent"`
	Installed  bool      `json:"installed"`
	Live       bool      `json:"live"`
	LastHookAt time.Time `json:"last_hook_at"`
}

func (s *Server) getAgents(w http.ResponseWriter, r *http.Request) {
	list, err := project.List(s.opts.Home)
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	installed := s.opts.HookHealth()
	now := time.Now()
	out := make([]agentDTO, 0, len(knownAgents))
	for _, agent := range knownAgents {
		d := agentDTO{Agent: agent, Installed: installed[agent]}
		for _, p := range list {
			if at := p.LastHook[agent]; at.After(d.LastHookAt) {
				d.LastHookAt = at
			}
		}
		d.Live = !d.LastHookAt.IsZero() && now.Sub(d.LastHookAt) <= liveWindow
		out = append(out, d)
	}
	writeData(w, out)
}
