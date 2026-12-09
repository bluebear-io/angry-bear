package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bluebear-io/angry-bear/internal/anger"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/state"
	"github.com/bluebear-io/angry-bear/internal/workspace"
)

const (
	defaultEventLimit = 500
	maxBodyBytes      = 1 << 20
)

func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects", s.getProjects)
	mux.HandleFunc("PUT /api/projects/skip", s.putSkip)
	mux.HandleFunc("GET /api/agents", s.getAgents)
	mux.HandleFunc("GET /api/skills", s.getSkills)
	mux.HandleFunc("GET /api/rules", s.getRules)
	mux.HandleFunc("POST /api/rules", s.addRule)
	mux.HandleFunc("PUT /api/rules/{index}", s.updateRule)
	mux.HandleFunc("DELETE /api/rules/{index}", s.deleteRule)
	mux.HandleFunc("GET /api/events", s.getEvents)
	mux.HandleFunc("DELETE /api/events", s.clearEvents)
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("PUT /api/settings", s.putSettings)
	mux.HandleFunc("GET /api/judge/runs", s.getRuns)
	mux.HandleFunc("GET /api/judge/runs/{id}", s.getRun)
	mux.HandleFunc("GET /api/anger", s.getAnger)
	mux.HandleFunc("GET /api/stream", s.stream)
}

func eventsLogPath(home string) string { return events.LogPath(home) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("writing response", "error", err)
	}
}

func writeData(w http.ResponseWriter, v any) {
	writeJSON(w, http.StatusOK, map[string]any{"data": v})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, what string, err error) {
	slog.Error(what, "error", err)
	writeError(w, http.StatusInternalServerError, fmt.Sprintf("%s: %v", what, err))
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

type skillDTO struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Source      string   `json:"source"`
	Agent       string   `json:"agent"`
	LoadedBy    []string `json:"loaded_by"`
}

// skillDTOs lists the project's skills with the agents that loaded each,
// read fresh from the state directory.
func skillDTOs(p *workspace.Project) []skillDTO {
	loaded := state.CollectLoadedSkills(p.StateDir)
	out := make([]skillDTO, 0, len(p.Skills))
	for _, sk := range p.Skills {
		d := skillDTO{Name: sk.Name, Description: sk.Description, Source: sk.Source, Agent: sk.Agent, LoadedBy: []string{}}
		if st := loaded[sk.Name]; st != nil {
			d.LoadedBy = nonNil(st.Agents)
		}
		out = append(out, d)
	}
	return out
}

func (s *Server) getSkills(w http.ResponseWriter, r *http.Request) {
	writeData(w, skillDTOs(s.project()))
}

type ruleDTO struct {
	Index   int    `json:"index"`
	Tool    string `json:"tool"`
	Path    string `json:"path"`
	Command string `json:"command,omitempty"`
	Skill   string `json:"skill"`
	Agent   string `json:"agent"`
	Source  string `json:"source"`
}

func ruleDTOs(p *workspace.Project) []ruleDTO {
	out := make([]ruleDTO, 0, len(p.Config.Tools))
	for i, rule := range p.Config.Tools {
		d := ruleDTO{Index: i, Tool: rule.Tool, Path: rule.Path, Command: rule.Command, Skill: rule.Skill, Agent: rule.Agent}
		if i < len(p.RuleSources) {
			d.Source = p.RuleSources[i]
		}
		out = append(out, d)
	}
	return out
}

func (s *Server) getRules(w http.ResponseWriter, r *http.Request) {
	writeData(w, ruleDTOs(s.project()))
}

type ruleBody struct {
	Rule        engine.Rule `json:"rule"`
	Destination string      `json:"destination"`
}

func validDestination(w http.ResponseWriter, d string) bool {
	if d != workspace.DestRepo && d != workspace.DestMachine {
		writeError(w, http.StatusBadRequest, `destination must be "repo" or "machine"`)
		return false
	}
	return true
}

func decodeRule(w http.ResponseWriter, r *http.Request) (ruleBody, bool) {
	var body ruleBody
	if !decode(w, r, &body) || !validDestination(w, body.Destination) {
		return ruleBody{}, false
	}
	if body.Rule.Tool == "" || body.Rule.Skill == "" {
		writeError(w, http.StatusBadRequest, "rule needs a tool and a skill")
		return ruleBody{}, false
	}
	return body, true
}

// editRules applies edit to a copy of the rules, saves them and reloads. edit
// returns a status and message to reject the change.
func (s *Server) editRules(w http.ResponseWriter, destination string, edit func(tools []engine.Rule) ([]engine.Rule, int, string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := engine.Config{Version: 1, Tools: append([]engine.Rule(nil), s.cur.Config.Tools...)}
	tools, status, msg := edit(cfg.Tools)
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	cfg.Tools = tools
	if err := workspace.SaveRulesTo(s.cur, cfg, destination); err != nil {
		serverError(w, "saving rules", err)
		return
	}
	p, err := workspace.Load(s.cur.Root)
	if err != nil {
		serverError(w, "reloading project", err)
		return
	}
	s.setCurrent(p)
	writeData(w, ruleDTOs(p))
}

func (s *Server) addRule(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeRule(w, r)
	if !ok {
		return
	}
	s.editRules(w, body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
		return append(tools, body.Rule), 0, ""
	})
}

func ruleIndex(w http.ResponseWriter, r *http.Request) (int, bool) {
	i, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || i < 0 {
		writeError(w, http.StatusBadRequest, "invalid rule index")
		return 0, false
	}
	return i, true
}

func (s *Server) updateRule(w http.ResponseWriter, r *http.Request) {
	i, ok := ruleIndex(w, r)
	if !ok {
		return
	}
	body, ok := decodeRule(w, r)
	if !ok {
		return
	}
	s.editRules(w, body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
		if i >= len(tools) {
			return nil, http.StatusNotFound, "no such rule"
		}
		tools[i] = body.Rule
		return tools, 0, ""
	})
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request) {
	i, ok := ruleIndex(w, r)
	if !ok {
		return
	}
	var body struct {
		Destination string `json:"destination"`
	}
	if !decode(w, r, &body) || !validDestination(w, body.Destination) {
		return
	}
	s.editRules(w, body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
		if i >= len(tools) {
			return nil, http.StatusNotFound, "no such rule"
		}
		return append(tools[:i], tools[i+1:]...), 0, ""
	})
}

type eventDTO struct {
	At      *time.Time `json:"at,omitempty"`
	Time    string     `json:"time"`
	Action  string     `json:"action"`
	Project string     `json:"project"`
	Session string     `json:"session"`
	Agent   string     `json:"agent"`
	Tool    string     `json:"tool"`
	Skill   string     `json:"skill"`
	Path    string     `json:"path"`
	Block   bool       `json:"is_block"`
	Load    bool       `json:"is_load"`
	Expire  bool       `json:"is_expire"`
}

func toEventDTO(e events.Event) eventDTO {
	d := eventDTO{
		Time: e.Time, Action: e.Action, Project: e.Project, Session: e.Session, Agent: e.Agent,
		Tool: e.Tool, Skill: e.Skill, Path: e.Path, Block: e.IsBlock, Load: e.IsLoad, Expire: e.IsExpire,
	}
	if !e.At.IsZero() {
		at := e.At
		d.At = &at
	}
	return d
}

func readEvents(path string) ([]events.Event, error) {
	data, err := os.ReadFile(path)
	if isNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// A hook may be mid-write: only complete lines count.
	data = data[:bytes.LastIndexByte(data, '\n')+1]
	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	return events.ParseAll(lines), nil
}

// eventDTOs is the events that match f, newest first, at most limit.
func (s *Server) eventDTOs(f filter, limit int) ([]eventDTO, error) {
	evs, err := readEvents(s.eventsPath())
	if err != nil {
		return nil, err
	}
	sc, err := s.newScope(f)
	if err != nil {
		return nil, err
	}
	out := []eventDTO{}
	for i := len(evs) - 1; i >= 0 && len(out) < limit; i-- {
		if sc.matchEvent(evs[i]) {
			out = append(out, toEventDTO(evs[i]))
		}
	}
	return out, nil
}

func (s *Server) getEvents(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilter(r, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit := defaultEventLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = n
	}
	out, err := s.eventDTOs(f, limit)
	if err != nil {
		serverError(w, "reading events", err)
		return
	}
	writeData(w, out)
}

func (s *Server) clearEvents(w http.ResponseWriter, r *http.Request) {
	if err := os.Remove(s.eventsPath()); err != nil && !isNotExist(err) {
		serverError(w, "clearing events", err)
		return
	}
	writeData(w, map[string]bool{"cleared": true})
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	writeData(w, s.project().Global)
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Settings engine.GlobalConfig `json:"settings"`
		Level    string              `json:"level"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.Level != "global" && body.Level != "project" {
		writeError(w, http.StatusBadRequest, `level must be "global" or "project"`)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := workspace.SaveSettings(s.cur, &body.Settings, body.Level); err != nil {
		serverError(w, "saving settings", err)
		return
	}
	p, err := workspace.Load(s.cur.Root)
	if err != nil {
		serverError(w, "reloading project", err)
		return
	}
	s.setCurrent(p)
	writeData(w, p.Global)
}

// runsDir is where the judge records its runs. Its state dir is machine-wide,
// shared by every repository.
func (s *Server) runsDir() (string, error) {
	cfg, err := engine.LoadGlobalDefaults()
	if err != nil {
		return "", fmt.Errorf("loading global config: %w", err)
	}
	return filepath.Join(judge.Resolve(cfg.Judge, s.opts.Home, "", nil).StateDir, "runs"), nil
}

// runList is the recorded runs that match f with their summary, newest
// first. The judge state dir is shared by every repository, so runs are
// matched by the project of their top. A run whose events cannot be read is
// left out, as the anger score leaves it out.
func (s *Server) runList(f filter) ([]runDTO, error) {
	dir, err := s.runsDir()
	if err != nil {
		return nil, err
	}
	metas, err := judge.ListRuns(dir)
	if err != nil {
		return nil, err
	}
	sc, err := s.newScope(f)
	if err != nil {
		return nil, err
	}
	runs := []runDTO{}
	for _, m := range metas {
		key := sc.runKey(m.Top)
		if !sc.matchRunProject(key) || m.Started.Before(f.since) {
			continue
		}
		run, err := s.readRunDTOOf(m.ID, key)
		if err != nil {
			slog.Warn("skipping unreadable judge run", "run", m.ID, "error", err)
			continue
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func (s *Server) getRuns(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilter(r, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	runs, err := s.runList(f)
	if err != nil {
		serverError(w, "listing judge runs", err)
		return
	}
	writeData(w, runs)
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || id == "." || id == ".." || filepath.Base(id) != id {
		writeError(w, http.StatusBadRequest, "invalid run id")
		return
	}
	dir, err := s.runsDir()
	if err != nil {
		serverError(w, "resolving judge runs dir", err)
		return
	}
	meta, evs, err := judge.ReadRun(dir, id)
	if isNotExist(err) {
		writeError(w, http.StatusNotFound, "no such run")
		return
	}
	if err != nil {
		serverError(w, "reading judge run", err)
		return
	}
	writeData(w, map[string]any{"meta": meta, "events": nonNil(evs), "summary": summarizeRun(meta, evs)})
}

type angerDTO struct {
	Score           int        `json:"score"`
	Level           string     `json:"level"`
	Next            int        `json:"next"`
	LastViolationAt *time.Time `json:"last_violation_at,omitempty"`
	LastPassAt      *time.Time `json:"last_pass_at,omitempty"`
}

func optTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// computeAnger scores the last 24 hours of the projects and agents f selects;
// f.since is ignored.
func (s *Server) computeAnger(f filter) (angerDTO, error) {
	evs, err := readEvents(s.eventsPath())
	if err != nil {
		return angerDTO{}, fmt.Errorf("reading events: %w", err)
	}
	sc, err := s.newScope(f)
	if err != nil {
		return angerDTO{}, err
	}
	var scored []events.Event
	for _, e := range evs {
		e.Project = sc.eventKey(e.Project)
		if !sc.skipped[e.Project] {
			scored = append(scored, e)
		}
	}
	runsDir, err := s.runsDir()
	if err != nil {
		return angerDTO{}, err
	}
	runs, err := judge.ListRuns(runsDir)
	if err != nil {
		return angerDTO{}, fmt.Errorf("listing judge runs: %w", err)
	}
	var verdicts []anger.RunVerdict
	for _, m := range runs {
		key := sc.runKey(m.Top)
		if sc.skipped[key] {
			continue
		}
		_, rev, err := judge.ReadRun(runsDir, m.ID)
		if err != nil {
			slog.Warn("skipping unreadable judge run", "run", m.ID, "error", err)
			continue
		}
		for _, e := range rev {
			if e.Type == judge.EventVerdict && e.Verdict != nil {
				verdicts = append(verdicts, anger.RunVerdict{Project: key, At: e.At, Verdict: e.Verdict})
			}
		}
	}
	a := anger.Compute(scored, verdicts, anger.Match{Projects: f.projects, Agents: f.agents}, time.Now())
	return angerDTO{
		Score: a.Score, Level: string(a.Level), Next: a.Next,
		LastViolationAt: optTime(a.LastViolationAt), LastPassAt: optTime(a.LastPassAt),
	}, nil
}

func (s *Server) getAnger(w http.ResponseWriter, r *http.Request) {
	a, err := s.computeAnger(parseSelection(r))
	if err != nil {
		serverError(w, "computing anger", err)
		return
	}
	writeData(w, a)
}

// topOf is the git top-level of root, which keys judge runs; root itself when
// it is not in a repository.
func topOf(root string) string {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return root
	}
	return strings.TrimSpace(string(out))
}
