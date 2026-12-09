package console

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/workspace"
)

// The project routes carry the project key as one URL-escaped path segment:
// a key such as "acme/widgets" travels as "acme%2Fwidgets".

type treeEntryDTO struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

type treeDTO struct {
	Dir     string         `json:"dir"`
	Entries []treeEntryDTO `json:"entries"`
}

// repoFiles lists the tracked and untracked-but-not-ignored files of root.
func repoFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files in %s: %w: %s", root, err, strings.TrimSpace(stderr.String()))
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}

// treeLevel is the entries directly inside dir ("" is the root): folders
// first, then files, each by name.
func treeLevel(files []string, dir string) []treeEntryDTO {
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	seen := map[string]bool{}
	var entries []treeEntryDTO
	for _, f := range files {
		rest, ok := strings.CutPrefix(f, prefix)
		if !ok {
			continue
		}
		name, _, nested := strings.Cut(rest, "/")
		if seen[name] {
			continue
		}
		seen[name] = true
		entries = append(entries, treeEntryDTO{Name: name, Path: prefix + name, Dir: nested})
	}
	slices.SortFunc(entries, func(a, b treeEntryDTO) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return nonNil(entries)
}

func (s *Server) getTree(w http.ResponseWriter, r *http.Request) {
	root, ok := s.requireProject(w, r.PathValue("key"))
	if !ok {
		return
	}
	dir := r.URL.Query().Get("dir")
	if dir != "" {
		err := engine.ValidateContextPath(dir)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	files, err := repoFiles(root)
	if err != nil {
		serverError(w, "listing files", err)
		return
	}
	writeJSON(w, http.StatusOK, treeDTO{Dir: dir, Entries: treeLevel(files, dir)})
}

type contextFileDTO struct {
	Path    string `json:"path"`
	Present bool   `json:"present"`
}

type contextDTO struct {
	Always []contextFileDTO `json:"always"`
	Picked []contextFileDTO `json:"picked"`
}

var alwaysContextFiles = []string{"AGENTS.md", "CLAUDE.md"}

func isRegularFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

// isPresent reports whether the commit judge would read p: a regular file
// inside root once symlinks resolve. Any other state is shown as missing.
func isPresent(root, p string) bool {
	return checkPickable(root, p) == nil
}

func (s *Server) contextDTO(root, key string) (contextDTO, error) {
	g, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		return contextDTO{}, fmt.Errorf("loading global config: %w", err)
	}
	out := contextDTO{Always: []contextFileDTO{}, Picked: []contextFileDTO{}}
	for _, name := range alwaysContextFiles {
		out.Always = append(out.Always, contextFileDTO{Path: name, Present: isPresent(root, name)})
	}
	for _, p := range engine.ContextPicks(g, key) {
		out.Picked = append(out.Picked, contextFileDTO{Path: p, Present: isPresent(root, p)})
	}
	return out, nil
}

func (s *Server) getContext(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	root, ok := s.requireProject(w, key)
	if !ok {
		return
	}
	out, err := s.contextDTO(root, key)
	if err != nil {
		serverError(w, "reading context files", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// checkPickable rejects a pick that is not a regular file inside root once
// symlinks are resolved.
func checkPickable(root, p string) error {
	err := engine.ValidateContextPath(p)
	if err != nil {
		return err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", root, err)
	}
	full, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(p)))
	if err != nil {
		return fmt.Errorf("context file %q: not found in the repository", p)
	}
	rel, err := filepath.Rel(realRoot, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("context file %q: resolves outside the repository", p)
	}
	if !isRegularFile(full) {
		return fmt.Errorf("context file %q: not a file", p)
	}
	return nil
}

func (s *Server) putContext(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	root, ok := s.requireProject(w, key)
	if !ok {
		return
	}
	var body struct {
		Picked []string `json:"picked"`
	}
	if !decode(w, r, &body) {
		return
	}
	s.editMu.Lock()
	defer s.editMu.Unlock()
	g, err := engine.LoadGlobalDefaultsFrom(s.opts.Home)
	if err != nil {
		serverError(w, "loading global config", err)
		return
	}
	// A saved pick may have left the checkout since: it stays pickable, shown
	// as missing, so one gone file does not block every other edit.
	saved := engine.ContextPicks(g, key)
	for _, p := range body.Picked {
		err = engine.ValidateContextPath(p)
		if err == nil && !slices.Contains(saved, p) {
			err = checkPickable(root, p)
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	err = engine.SetContextPicks(s.opts.Home, key, body.Picked)
	if err != nil {
		serverError(w, "saving context files", err)
		return
	}
	out, err := s.contextDTO(root, key)
	if err != nil {
		serverError(w, "reading context files", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type checkDTO struct {
	Pattern     string `json:"pattern"`
	Destination string `json:"destination"`
}

type checkSkillDTO struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Global      bool       `json:"global"`
	Checks      []checkDTO `json:"checks"`
}

type checksDTO struct {
	MachineAvailable bool `json:"machine_available"`
	// MachineReason says why checks cannot be saved on this machine, in the
	// words a save there is refused with.
	MachineReason string          `json:"machine_reason,omitempty"`
	Skills        []checkSkillDTO `json:"skills"`
}

// newCheckTools are the rule tools a check added here writes.
var newCheckTools = []string{"Edit", "Write"}

func repoRulesDir(root string) string { return filepath.Join(root, ".angry-bear") }

// destinationDir is the folder of the rules file of destination, or an
// error when the project has no such file: without a repo identity the
// machine file would be the repo file.
func destinationDir(p *workspace.Project, destination string) (string, error) {
	switch destination {
	case workspace.DestRepo:
		return repoRulesDir(p.Root), nil
	case workspace.DestMachine:
		if p.RepoConfigDir == "" {
			return "", fmt.Errorf("this project has no remote, so it has no machine-level rules")
		}
		return p.RepoConfigDir, nil
	}
	return "", fmt.Errorf(`destination must be "repo" or "machine"`)
}

func readDestination(p *workspace.Project, destination string) ([]engine.Rule, error) {
	dir, err := destinationDir(p, destination)
	if err != nil {
		return nil, err
	}
	matched, err := engine.LoadConfigFromDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading %s rules: %w", destination, err)
	}
	rules := make([]engine.Rule, 0, len(matched))
	for _, m := range matched {
		rules = append(rules, m.Rule)
	}
	return rules, nil
}

func (s *Server) checksDTO(root, key string) (checksDTO, error) {
	p, err := workspace.Load(root)
	if err != nil {
		return checksDTO{}, fmt.Errorf("loading project: %w", err)
	}
	skills, err := s.projectSkills(key, root)
	if err != nil {
		return checksDTO{}, err
	}
	machineReason := destinationProblem(p, workspace.DestMachine)
	destinations := []string{workspace.DestRepo}
	if machineReason == "" {
		destinations = append(destinations, workspace.DestMachine)
	}
	checks := map[string][]checkDTO{}
	for _, dest := range destinations {
		rules, err := readDestination(p, dest)
		if err != nil {
			return checksDTO{}, err
		}
		for _, rule := range rules {
			if !rule.IsFileCheck() {
				continue
			}
			c := checkDTO{Pattern: rule.Path, Destination: dest}
			if !slices.Contains(checks[rule.Skill], c) {
				checks[rule.Skill] = append(checks[rule.Skill], c)
			}
		}
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return checksDTO{}, fmt.Errorf("resolving %s: %w", root, err)
	}
	out := checksDTO{MachineAvailable: machineReason == "", MachineReason: machineReason, Skills: []checkSkillDTO{}}
	index := map[string]int{}
	for _, sk := range skills {
		global := !inside(realRoot, sk.Source)
		i, ok := index[sk.Name]
		if ok {
			out.Skills[i].Global = out.Skills[i].Global && global
			continue
		}
		index[sk.Name] = len(out.Skills)
		out.Skills = append(out.Skills, checkSkillDTO{Name: sk.Name, Description: sk.Description, Global: global, Checks: nonNil(checks[sk.Name])})
	}
	return out, nil
}

// inside reports whether the file lies under dir once its symlinks resolve.
func inside(dir, file string) bool {
	real, err := filepath.EvalSymlinks(file)
	if err != nil {
		real = file
	}
	rel, err := filepath.Rel(dir, real)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s *Server) getChecks(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	root, ok := s.requireProject(w, key)
	if !ok {
		return
	}
	out, err := s.checksDTO(root, key)
	if err != nil {
		serverError(w, "reading checks", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type checkBody struct {
	Skill       string    `json:"skill"`
	Pattern     string    `json:"pattern"`
	Destination string    `json:"destination"`
	Replace     *checkDTO `json:"replace,omitempty"`
}

func validCheck(w http.ResponseWriter, skill, pattern string) bool {
	if skill == "" || strings.TrimSpace(pattern) == "" {
		writeError(w, http.StatusBadRequest, "a check needs a skill and a pattern")
		return false
	}
	return true
}

// splitCheck separates the rules of skill's check of pattern from the rest:
// one check may be several rules, of any tools and agents.
func splitCheck(rules []engine.Rule, skill, pattern string) ([]engine.Rule, []engine.Rule) {
	kept := make([]engine.Rule, 0, len(rules))
	var check []engine.Rule
	for _, rule := range rules {
		if rule.IsFileCheck() && rule.Skill == skill && rule.Path == pattern {
			check = append(check, rule)
			continue
		}
		kept = append(kept, rule)
	}
	return kept, check
}

func newCheck(skill, pattern string) []engine.Rule {
	out := make([]engine.Rule, 0, len(newCheckTools))
	for _, tool := range newCheckTools {
		out = append(out, engine.Rule{Tool: tool, Path: pattern, Skill: skill, Agent: "*"})
	}
	return out
}

// repointed is check moved to pattern, each rule keeping its tool and agent.
func repointed(check []engine.Rule, pattern string) []engine.Rule {
	out := make([]engine.Rule, 0, len(check))
	for _, rule := range check {
		rule.Path = pattern
		out = append(out, rule)
	}
	return out
}

func withRules(rules, add []engine.Rule) []engine.Rule {
	out := slices.Clone(rules)
	for _, rule := range add {
		if !slices.Contains(out, rule) {
			out = append(out, rule)
		}
	}
	return out
}

func (s *Server) writeDestination(p *workspace.Project, destination string, rules []engine.Rule) error {
	return workspace.SaveRulesTo(p, engine.Config{Version: 1, Tools: rules}, destination)
}

// changeChecks loads the project, lets edit write its rule files, and
// answers with the project's checks. edit returns a status and message to
// reject the change before it writes anything.
func (s *Server) changeChecks(w http.ResponseWriter, key string, edit func(p *workspace.Project) (int, string, error)) {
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
	status, msg, err := edit(p)
	if err != nil {
		serverError(w, "saving checks", err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	out, err := s.checksDTO(root, key)
	if err != nil {
		serverError(w, "reading checks", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func destinationProblem(p *workspace.Project, destination string) string {
	_, err := destinationDir(p, destination)
	if err != nil {
		return err.Error()
	}
	return ""
}

func (s *Server) putCheck(w http.ResponseWriter, r *http.Request) {
	var body checkBody
	if !decode(w, r, &body) || !validCheck(w, body.Skill, body.Pattern) {
		return
	}
	if body.Replace != nil && strings.TrimSpace(body.Replace.Pattern) == "" {
		writeError(w, http.StatusBadRequest, "replace needs a pattern")
		return
	}
	s.changeChecks(w, r.PathValue("key"), func(p *workspace.Project) (int, string, error) {
		msg := destinationProblem(p, body.Destination)
		if msg != "" {
			return http.StatusBadRequest, msg, nil
		}
		target, err := readDestination(p, body.Destination)
		if err != nil {
			return 0, "", err
		}
		if body.Replace == nil {
			return 0, "", s.writeDestination(p, body.Destination, withRules(target, newCheck(body.Skill, body.Pattern)))
		}
		msg = destinationProblem(p, body.Replace.Destination)
		if msg != "" {
			return http.StatusBadRequest, msg, nil
		}
		if body.Replace.Destination == body.Destination {
			rest, check := splitCheck(target, body.Skill, body.Replace.Pattern)
			if len(check) == 0 {
				return http.StatusNotFound, "no such check", nil
			}
			return 0, "", s.writeDestination(p, body.Destination, withRules(rest, repointed(check, body.Pattern)))
		}
		old, err := readDestination(p, body.Replace.Destination)
		if err != nil {
			return 0, "", err
		}
		rest, check := splitCheck(old, body.Skill, body.Replace.Pattern)
		if len(check) == 0 {
			return http.StatusNotFound, "no such check", nil
		}
		err = s.writeDestination(p, body.Destination, withRules(target, repointed(check, body.Pattern)))
		if err != nil {
			return 0, "", err
		}
		return 0, "", s.writeDestination(p, body.Replace.Destination, rest)
	})
}

func (s *Server) deleteCheck(w http.ResponseWriter, r *http.Request) {
	var body checkBody
	if !decode(w, r, &body) || !validCheck(w, body.Skill, body.Pattern) {
		return
	}
	s.changeChecks(w, r.PathValue("key"), func(p *workspace.Project) (int, string, error) {
		msg := destinationProblem(p, body.Destination)
		if msg != "" {
			return http.StatusBadRequest, msg, nil
		}
		rules, err := readDestination(p, body.Destination)
		if err != nil {
			return 0, "", err
		}
		rest, check := splitCheck(rules, body.Skill, body.Pattern)
		if len(check) == 0 {
			return http.StatusNotFound, "no such check", nil
		}
		return 0, "", s.writeDestination(p, body.Destination, rest)
	})
}
