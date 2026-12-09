package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bluebear-io/angry-bear/internal/anger"
	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/bluebear-io/angry-bear/internal/scanner"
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
	mux.HandleFunc("GET /api/projects/{key}/tree", s.getTree)
	mux.HandleFunc("GET /api/projects/{key}/context", s.getContext)
	mux.HandleFunc("PUT /api/projects/{key}/context", s.putContext)
	mux.HandleFunc("GET /api/projects/{key}/checks", s.getChecks)
	mux.HandleFunc("PUT /api/projects/{key}/checks", s.putCheck)
	mux.HandleFunc("DELETE /api/projects/{key}/checks", s.deleteCheck)
	mux.HandleFunc("GET /api/agents", s.getAgents)
	mux.HandleFunc("GET /api/skills", s.getSkills)
	mux.HandleFunc("GET /api/skills/{name}/content", s.getSkillContent)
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
	mux.HandleFunc("GET /api/judge/runs/{id}/checkers/{n}", s.getCheckerReview)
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

// globalProject is the project a user-level skill is listed under.
const globalProject = "global"

type skillDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Project is the project key, or "global" for a user-level skill.
	Project string `json:"project"`
	// Checks are the file patterns the skill checks in this project.
	Checks   []string `json:"checks"`
	LoadedBy []string `json:"loaded_by"`
}

type projectSkillsDTO struct {
	Project string     `json:"project"`
	Name    string     `json:"name"`
	Skills  []skillDTO `json:"skills"`
}

// skillDTOs lists a project's skills with their checks and the agents that
// loaded each, read fresh from stateDir. A non-empty agents set narrows
// loaded_by to those agents.
func skillDTOs(key string, checks checksDTO, stateDir string, agents map[string]bool) []skillDTO {
	loaded := state.CollectLoadedSkills(stateDir)
	out := make([]skillDTO, 0, len(checks.Skills))
	for _, sk := range checks.Skills {
		d := skillDTO{Name: sk.Name, Description: sk.Description, Project: key, Checks: []string{}, LoadedBy: []string{}}
		if sk.Global {
			d.Project = globalProject
		}
		for _, c := range sk.Checks {
			if !slices.Contains(d.Checks, c.Pattern) {
				d.Checks = append(d.Checks, c.Pattern)
			}
		}
		st := loaded[sk.Name]
		if st != nil {
			for _, agent := range st.Agents {
				if len(agents) == 0 || agents[agent] {
					d.LoadedBy = append(d.LoadedBy, agent)
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// projectSkills scans a checkout of project key under the settings the hooks
// apply to it: the machine defaults merged with its repo config dir.
func (s *Server) projectSkills(key, root string) ([]scanner.Skill, error) {
	// A project without a remote has no repo config dir: "" merges nothing.
	dir, _ := project.ConfigDir(s.opts.Home, key)
	g, err := engine.LoadGlobalConfigFromDirWith(s.opts.Home, dir)
	if err != nil {
		return nil, fmt.Errorf("loading settings of %s: %w", key, err)
	}
	return workspace.Skills(root, g)
}

func (s *Server) getSkills(w http.ResponseWriter, r *http.Request) {
	f := parseSelection(r)
	checkouts, err := s.selectedCheckouts(f)
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	out := make([]projectSkillsDTO, 0, len(checkouts))
	for _, c := range checkouts {
		checks, err := s.checksDTO(c.root, c.key)
		if err != nil {
			serverError(w, "loading skills of "+c.key, err)
			return
		}
		out = append(out, projectSkillsDTO{Project: c.key, Name: c.name, Skills: skillDTOs(c.key, checks, engine.ResolveStateDir(c.root), f.agents)})
	}
	writeData(w, out)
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

type projectRulesDTO struct {
	Project string    `json:"project"`
	Rules   []ruleDTO `json:"rules"`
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
	checkouts, err := s.selectedCheckouts(parseSelection(r))
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	out := make([]projectRulesDTO, 0, len(checkouts))
	for _, c := range checkouts {
		p, err := workspace.Load(c.root)
		if err != nil {
			serverError(w, "loading project "+c.key, err)
			return
		}
		out = append(out, projectRulesDTO{Project: c.key, Rules: ruleDTOs(p)})
	}
	writeData(w, out)
}

type ruleBody struct {
	Rule        engine.Rule `json:"rule"`
	Destination string      `json:"destination"`
}

type newRuleBody struct {
	Project string `json:"project"`
	ruleBody
}

func validDestination(w http.ResponseWriter, d string) bool {
	if d != workspace.DestRepo && d != workspace.DestMachine {
		writeError(w, http.StatusBadRequest, `destination must be "repo" or "machine"`)
		return false
	}
	return true
}

func validRule(w http.ResponseWriter, body ruleBody) bool {
	if !validDestination(w, body.Destination) {
		return false
	}
	if body.Rule.Tool == "" || body.Rule.Skill == "" {
		writeError(w, http.StatusBadRequest, "rule needs a tool and a skill")
		return false
	}
	return true
}

// editRules applies edit to a copy of the project's rules, saves them and
// answers with the reloaded rules. edit returns a status and message to
// reject the change.
func (s *Server) editRules(w http.ResponseWriter, key, destination string, edit func(tools []engine.Rule) ([]engine.Rule, int, string)) {
	root, ok := s.requireProject(w, key)
	if !ok {
		return
	}
	s.editMu.Lock()
	defer s.editMu.Unlock()
	p, err := workspace.Load(root)
	if err != nil {
		serverError(w, "loading project", err)
		return
	}
	cfg := engine.Config{Version: 1, Tools: append([]engine.Rule(nil), p.Config.Tools...)}
	tools, status, msg := edit(cfg.Tools)
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	cfg.Tools = tools
	if err := workspace.SaveRulesTo(p, cfg, destination); err != nil {
		serverError(w, "saving rules", err)
		return
	}
	reloaded, err := workspace.Load(root)
	if err != nil {
		serverError(w, "reloading project", err)
		return
	}
	writeData(w, projectRulesDTO{Project: key, Rules: ruleDTOs(reloaded)})
}

func (s *Server) addRule(w http.ResponseWriter, r *http.Request) {
	var body newRuleBody
	if !decode(w, r, &body) || !validRule(w, body.ruleBody) {
		return
	}
	s.editRules(w, body.Project, body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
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
	var body ruleBody
	if !decode(w, r, &body) || !validRule(w, body) {
		return
	}
	s.editRules(w, r.URL.Query().Get("project"), body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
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
	s.editRules(w, r.URL.Query().Get("project"), body.Destination, func(tools []engine.Rule) ([]engine.Rule, int, string) {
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
	Key     string     `json:"key"`
	Session string     `json:"session"`
	Agent   string     `json:"agent"`
	Tool    string     `json:"tool"`
	Skill   string     `json:"skill"`
	Path    string     `json:"path"`
	Block   bool       `json:"is_block"`
	Load    bool       `json:"is_load"`
	Expire  bool       `json:"is_expire"`
}

// toEventDTO converts e; key is the project key its project name resolves to.
func toEventDTO(e events.Event, key string) eventDTO {
	d := eventDTO{
		Time: e.Time, Action: e.Action, Project: e.Project, Key: key, Session: e.Session, Agent: e.Agent,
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
			out = append(out, toEventDTO(evs[i], sc.eventKey(evs[i].Project)))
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

// Settings levels: what PUT /api/settings writes for a project selection.
const (
	levelGlobal  = "global"  // no project selected: the machine config.json
	levelProject = "project" // one project with a remote: its repo config dir's config.json
	levelNone    = "none"    // several projects, or one without a remote: read-only machine defaults
)

type settingsDTO struct {
	Settings      *engine.GlobalConfig `json:"settings"`
	EditableLevel string               `json:"editable_level"`
	// The choices the judge's model and effort settings accept.
	JudgeModels   []engine.JudgeModel `json:"judge_models"`
	JudgeEfforts  []string            `json:"judge_efforts"`
	JudgeDefaults judgeDefaults       `json:"judge_defaults"`
}

type judgeDefaults struct {
	CheckerModel string `json:"checker_model"`
	ParentModel  string `json:"parent_model"`
	Effort       string `json:"effort"`
}

// settingsLevel resolves the selection's settings level and, for one
// project, the repo config dir the hooks read its settings from.
func (s *Server) settingsLevel(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	keys := r.URL.Query()["project"]
	switch len(keys) {
	case 0:
		return levelGlobal, "", true
	case 1:
		p, ok := s.lookupProject(w, keys[0])
		if !ok {
			return "", "", false
		}
		dir, ok := project.ConfigDir(s.opts.Home, p.Key)
		if !ok {
			return levelNone, "", true
		}
		return levelProject, dir, true
	default:
		return levelNone, "", true
	}
}

func (s *Server) loadSettings(level, dir string) (settingsDTO, error) {
	if level == levelProject {
		g, err := engine.LoadGlobalConfigFromDirWith(s.opts.Home, dir)
		if err != nil {
			return settingsDTO{}, fmt.Errorf("loading project settings: %w", err)
		}
		return newSettingsDTO(g, level), nil
	}
	g, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		return settingsDTO{}, fmt.Errorf("loading global config: %w", err)
	}
	return newSettingsDTO(g, level), nil
}

func newSettingsDTO(g *engine.GlobalConfig, level string) settingsDTO {
	return settingsDTO{Settings: g, EditableLevel: level, JudgeModels: engine.JudgeModels, JudgeEfforts: engine.JudgeEfforts,
		JudgeDefaults: judgeDefaults{CheckerModel: judge.DefaultCheckerModel, ParentModel: judge.DefaultParentModel, Effort: judge.DefaultEffort},
	}
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	level, dir, ok := s.settingsLevel(w, r)
	if !ok {
		return
	}
	d, err := s.loadSettings(level, dir)
	if err != nil {
		serverError(w, "loading settings", err)
		return
	}
	writeData(w, d)
}

// putSettings takes the full effective settings the selection should have.
// The skip list is managed by PUT /api/projects/skip: the machine file keeps
// its own and a project file never holds one.
func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	level, dir, ok := s.settingsLevel(w, r)
	if !ok {
		return
	}
	if level == levelNone {
		writeError(w, http.StatusBadRequest, "settings are read-only for several projects or a project without a remote; select one repository or none")
		return
	}
	var body engine.GlobalConfig
	if !decode(w, r, &body) {
		return
	}
	err := engine.ValidateJudge(body.Judge)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.editMu.Lock()
	defer s.editMu.Unlock()
	machine, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		serverError(w, "loading global config", err)
		return
	}
	if level == levelGlobal {
		m, err := configMap(&body)
		if err != nil {
			serverError(w, "saving settings", err)
			return
		}
		if err := writeSettings(engine.GlobalConfigPath(s.opts.Home), m); err != nil {
			serverError(w, "saving settings", err)
			return
		}
	} else {
		over, status, msg := projectOverrides(machine, &body)
		if status != 0 {
			writeError(w, status, msg)
			return
		}
		if err := writeSettings(filepath.Join(dir, "config.json"), over); err != nil {
			serverError(w, "saving settings", err)
			return
		}
	}
	d, err := s.loadSettings(level, dir)
	if err != nil {
		serverError(w, "reloading settings", err)
		return
	}
	writeData(w, d)
}

func configMap(g *engine.GlobalConfig) (map[string]any, error) {
	data, err := json.Marshal(g)
	if err != nil {
		return nil, fmt.Errorf("encoding settings: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("decoding settings: %w", err)
	}
	delete(m, "skipped_projects")
	return m, nil
}

// changedKeys is the entries of want whose value differs from base.
func changedKeys(base, want map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range want {
		if !reflect.DeepEqual(base[k], v) {
			out[k] = v
		}
	}
	return out
}

// projectOverrides is the repo config.json that gives a project the desired
// effective settings: only the values that differ from the machine defaults,
// so every other value keeps following the machine. It rejects a desired
// value the merge cannot express, such as clearing a machine value.
func projectOverrides(machine, desired *engine.GlobalConfig) (map[string]any, int, string) {
	m, err := configMap(machine)
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	d, err := configMap(desired)
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	mJudge, _ := m["judge"].(map[string]any)
	dJudge, _ := d["judge"].(map[string]any)
	delete(m, "judge")
	delete(d, "judge")
	over := changedKeys(m, d)
	if judge := changedKeys(mJudge, dJudge); len(judge) > 0 {
		over["judge"] = judge
	}

	data, err := json.Marshal(over)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Sprintf("encoding overrides: %v", err)
	}
	var candidate engine.GlobalConfig
	if err := json.Unmarshal(data, &candidate); err != nil {
		return nil, http.StatusInternalServerError, fmt.Sprintf("decoding overrides: %v", err)
	}
	got, err := configMap(engine.MergeRepoConfig(machine, &candidate))
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	want, err := configMap(desired)
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	if lost := changedKeys(got, want); len(lost) > 0 {
		names := slices.Sorted(maps.Keys(lost))
		return nil, http.StatusBadRequest, "a project cannot clear or zero these machine settings: " + strings.Join(names, ", ")
	}
	return over, 0, ""
}

// settingsKeys is every key of engine.GlobalConfig a settings save owns; the
// skip list is owned by PUT /api/projects/skip.
func settingsKeys() []string {
	t := reflect.TypeFor[engine.GlobalConfig]()
	var out []string
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "skipped_projects" {
			out = append(out, name)
		}
	}
	return out
}

// writeSettings replaces the settings keys of the config file at path with
// values, keeping the skip list and any key this version does not know.
func writeSettings(path string, values map[string]any) error {
	return engine.UpdateConfigFile(path, func(cfg map[string]any) {
		for _, k := range settingsKeys() {
			delete(cfg, k)
		}
		maps.Copy(cfg, values)
	})
}

// runsDir is where the judge records its runs. Its state dir is machine-wide,
// shared by every repository.
func (s *Server) runsDir() (string, error) {
	cfg, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		return "", fmt.Errorf("loading global config: %w", err)
	}
	return filepath.Join(judge.StateDir(cfg.Judge, s.opts.Home), "runs"), nil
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
		key := sc.runKey(m)
		if !sc.selects(key) || m.Started.Before(f.since) {
			continue
		}
		run, err := readRunDTO(dir, m.ID, sc)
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

// readRequestedRun reads the run the request's id names, writing the error
// response when it cannot.
func (s *Server) readRequestedRun(w http.ResponseWriter, r *http.Request) (string, judge.RunMeta, []judge.RunEvent, bool) {
	id := r.PathValue("id")
	if id == "" || id == "." || id == ".." || filepath.Base(id) != id {
		writeError(w, http.StatusBadRequest, "invalid run id")
		return "", judge.RunMeta{}, nil, false
	}
	dir, err := s.runsDir()
	if err != nil {
		serverError(w, "resolving judge runs dir", err)
		return "", judge.RunMeta{}, nil, false
	}
	meta, evs, err := judge.ReadRun(dir, id)
	if isNotExist(err) {
		writeError(w, http.StatusNotFound, "no such run")
		return "", judge.RunMeta{}, nil, false
	}
	if err != nil {
		serverError(w, "reading judge run", err)
		return "", judge.RunMeta{}, nil, false
	}
	return dir, meta, evs, true
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	_, meta, evs, ok := s.readRequestedRun(w, r)
	if !ok {
		return
	}
	sc, err := s.newScope(filter{})
	if err != nil {
		serverError(w, "resolving the run's project", err)
		return
	}
	key := sc.runKey(meta)
	writeData(w, map[string]any{
		"meta": meta, "events": nonNil(evs), "summary": summarizeRun(meta, evs),
		"project": key, "project_name": sc.runName(key), "judge_models": engine.JudgeModels,
	})
}

func (s *Server) getCheckerReview(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid checker index")
		return
	}
	dir, meta, evs, ok := s.readRequestedRun(w, r)
	if !ok {
		return
	}
	if n < 0 || n >= len(meta.Checkers) {
		writeError(w, http.StatusNotFound, "no such checker")
		return
	}
	review, err := judge.ReviewChecker(dir, meta, evs, n)
	if err != nil {
		serverError(w, "reviewing judge checker", err)
		return
	}
	writeData(w, review)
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
		key := sc.runKey(m)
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
