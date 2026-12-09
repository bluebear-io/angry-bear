package console

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/bluebear-io/angry-bear/internal/scanner"
)

type skillContentDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Project is the project key, or "global" for a user-level skill.
	Project string `json:"project"`
	// Markdown is the skill file without its frontmatter.
	Markdown string `json:"markdown"`
}

// checkoutOf is the checkout of a detected, non-skipped project key, or ""
// when there is none.
func (s *Server) checkoutOf(key string) (string, error) {
	sc, err := s.newScope(filter{})
	if err != nil {
		return "", err
	}
	for _, p := range sc.list {
		if p.Key != key || sc.skipped[key] {
			continue
		}
		root, ok := project.ExistingRoot(p)
		if !ok {
			return "", nil
		}
		return root, nil
	}
	return "", nil
}

// resolveSkill picks the skill file the project's scan found for name,
// preferring one inside the checkout, as the project's checks label it.
func resolveSkill(skills []scanner.Skill, realRoot, name string) (scanner.Skill, bool, bool) {
	var first *scanner.Skill
	for i, sk := range skills {
		if sk.Name != name {
			continue
		}
		if inside(realRoot, sk.Source) {
			return sk, false, true
		}
		if first == nil {
			first = &skills[i]
		}
	}
	if first == nil {
		return scanner.Skill{}, false, false
	}
	return *first, true, true
}

// getSkillContent serves a skill's file by project key and skill name only:
// the file is the one the project's skill scan resolved, never a path from
// the request.
func (s *Server) getSkillContent(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	key := r.URL.Query().Get("project")
	root, err := s.checkoutOf(key)
	if err != nil {
		serverError(w, "listing projects", err)
		return
	}
	if root == "" {
		writeError(w, http.StatusNotFound, "no such project")
		return
	}
	skills, err := s.projectSkills(key, root)
	if err != nil {
		serverError(w, "loading skills of "+key, err)
		return
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		serverError(w, "resolving checkout", fmt.Errorf("resolving %s: %w", root, err))
		return
	}
	sk, global, ok := resolveSkill(skills, realRoot, name)
	if !ok {
		writeError(w, http.StatusNotFound, "no such skill")
		return
	}
	data, err := os.ReadFile(sk.Source)
	if err != nil {
		serverError(w, "reading skill "+name, err)
		return
	}
	out := skillContentDTO{Name: sk.Name, Description: sk.Description, Project: key, Markdown: scanner.StripFrontmatter(data)}
	if global {
		out.Project = globalProject
	}
	writeJSON(w, http.StatusOK, out)
}
