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
	mux.HandleFunc("POST /api/projects/select", s.selectProject)
	mux.HandleFunc("GET /api/skills", s.getSkills)
	mux.HandleFunc("GET /api/rules", s.getRules)
	mux.HandleFunc("POST /api/rules", s.addRule)
	mux.HandleFunc("PUT /api/rules/{index}", s.updateRule)
	mux.HandleFunc("DELETE /api/rules/{index}", s.deleteRule)
	mux.HandleFunc("GET /api/events", s.getEvents)
	mux.HandleFunc("DELETE /api/events", s.clearEvents)
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("PUT /api/settings", s.putSettings)
	mux.HandleFunc("GET /api/hooks", s.getHooks)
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

type projectDTO struct {
	Root          string   `json:"root"`
	Name          string   `json:"name"`
	ConfigPath    string   `json:"config_path"`
	RepoConfigDir string   `json:"repo_config_dir"`
	StateDir      string   `json:"state_dir"`
	Paths         []string `json:"paths"`
}

func toProjectDTO(p *workspace.Project) projectDTO {
	return projectDTO{
		Root: p.Root, Name: p.Name, ConfigPath: p.ConfigPath,
		RepoConfigDir: p.RepoConfigDir, StateDir: p.StateDir, Paths: nonNil(p.Paths),
	}
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

type knownProjectDTO struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	RepoSlug   string   `json:"repo_slug"`
	LocalPaths []string `json:"local_paths"`
	Agents     []string `json:"agents"`
}

func (s *Server) getProjects(w http.ResponseWriter, r *http.Request) {
	all, err := workspace.Projects()
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	known := make([]knownProjectDTO, 0, len(all))
	for _, p := range all {
		known = append(known, knownProjectDTO{
			Name: p.Name, Path: p.Path, RepoSlug: p.RepoSlug,
			LocalPaths: nonNil(p.LocalPaths), Agents: nonNil(p.Agents),
		})
	}
	writeData(w, map[string]any{"current": toProjectDTO(s.project()), "projects": known})
}

func (s *Server) selectProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Root string `json:"root"`
	}
	if !decode(w, r, &body) {
		return
	}
	info, err := os.Stat(body.Root)
	if err != nil || !info.IsDir() {
		writeError(w, http.StatusBadRequest, "root is not a directory")
		return
	}
	p, err := workspace.Load(body.Root)
	if err != nil {
		serverError(w, "loading project", err)
		return
	}
	s.mu.Lock()
	s.setCurrent(p)
	s.mu.Unlock()
	s.retargetStream()
	writeData(w, toProjectDTO(p))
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

func (s *Server) eventDTOs(limit int) ([]eventDTO, error) {
	evs, err := readEvents(s.eventsPath())
	if err != nil {
		return nil, err
	}
	if len(evs) > limit {
		evs = evs[len(evs)-limit:]
	}
	out := make([]eventDTO, 0, len(evs))
	for _, e := range evs {
		out = append(out, toEventDTO(e))
	}
	return out, nil
}

func (s *Server) getEvents(w http.ResponseWriter, r *http.Request) {
	limit := defaultEventLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = n
	}
	out, err := s.eventDTOs(limit)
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

func (s *Server) getHooks(w http.ResponseWriter, r *http.Request) {
	writeData(w, s.opts.HookHealth())
}

// runsDir is where the current project's judge records its runs.
func (s *Server) runsDir() string {
	p := s.project()
	set := judge.Resolve(p.Global.Judge, s.opts.Home, s.top(), p.Global.SkillPaths)
	return filepath.Join(set.StateDir, "runs")
}

// runList is every recorded run of the current project with its summary,
// newest first. The judge state dir is shared by every repository, so runs
// are matched by their top. A run whose events cannot be read is left out, as
// the anger score leaves it out.
func (s *Server) runList() ([]runDTO, error) {
	metas, err := judge.ListRuns(s.runsDir())
	if err != nil {
		return nil, err
	}
	top := s.top()
	runs := []runDTO{}
	for _, m := range metas {
		if m.Top != top {
			continue
		}
		run, err := s.readRunDTO(m.ID)
		if err != nil {
			slog.Warn("skipping unreadable judge run", "run", m.ID, "error", err)
			continue
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func (s *Server) getRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.runList()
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
	meta, evs, err := judge.ReadRun(s.runsDir(), id)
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
	ProjectRoot     string     `json:"project_root"`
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

func (s *Server) computeAnger() (angerDTO, error) {
	p := s.project()
	evs, err := readEvents(s.eventsPath())
	if err != nil {
		return angerDTO{}, fmt.Errorf("reading events: %w", err)
	}
	top := s.top()
	runsDir := s.runsDir()
	runs, err := judge.ListRuns(runsDir)
	if err != nil {
		return angerDTO{}, fmt.Errorf("listing judge runs: %w", err)
	}
	var verdicts []anger.RunVerdict
	for _, m := range runs {
		_, rev, err := judge.ReadRun(runsDir, m.ID)
		if err != nil {
			slog.Warn("skipping unreadable judge run", "run", m.ID, "error", err)
			continue
		}
		for _, e := range rev {
			if e.Type == judge.EventVerdict && e.Verdict != nil {
				verdicts = append(verdicts, anger.RunVerdict{Top: m.Top, At: e.At, Verdict: e.Verdict})
			}
		}
	}
	a := anger.Compute(evs, verdicts, hookProjectName(p.Root), top, time.Now())
	return angerDTO{
		ProjectRoot: p.Root, Score: a.Score, Level: string(a.Level), Next: a.Next,
		LastViolationAt: optTime(a.LastViolationAt), LastPassAt: optTime(a.LastPassAt),
	}, nil
}

func (s *Server) getAnger(w http.ResponseWriter, r *http.Request) {
	a, err := s.computeAnger()
	if err != nil {
		serverError(w, "computing anger", err)
		return
	}
	writeData(w, a)
}

// hookProjectName is the project name the hooks write to events.log.
func hookProjectName(root string) string {
	if repo := engine.ResolveRepoIdentity(root); repo != nil {
		return repo.Slug
	}
	return filepath.Base(root)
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
