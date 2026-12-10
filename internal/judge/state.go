package judge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Store keeps the judge's state in one directory.
type Store struct {
	Dir string
	// Now is the clock (tests set it).
	Now func() time.Time
}

// NewStore returns a store in dir.
func NewStore(dir string) *Store { return &Store{Dir: dir, Now: time.Now} }

var unsafeRe = regexp.MustCompile(`[^A-Za-z0-9]`)

func safe(s string) string { return unsafeRe.ReplaceAllString(s, "_") }

func (s *Store) path(name string) string { return filepath.Join(s.Dir, name) }

func (s *Store) writeJSON(name string, v any) error {
	if err := ensureDir(s.Dir); err != nil {
		return fmt.Errorf("creating judge state dir: %w", err)
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", name, err)
	}
	return os.WriteFile(s.path(name), data, 0o644)
}

// readJSON reads name into v; false when it is missing or unreadable.
func (s *Store) readJSON(name string, v any) bool {
	data, err := os.ReadFile(s.path(name))
	if err != nil {
		return false
	}
	return json.Unmarshal(data, v) == nil
}

// JudgedState is what the judge last judged on a branch.
type JudgedState struct {
	Head           string      `json:"head"`
	OpenViolations []Violation `json:"openViolations"`
}

func judgedName(top, branch string) string {
	return "judged-" + safe(top) + "-" + safe(branch) + ".json"
}

// RememberJudged records the HEAD judged on branch of top and the violations
// its verdict left open (none on a pass).
func (s *Store) RememberJudged(top, branch, head string, open []Violation) error {
	return s.writeJSON(judgedName(top, branch), JudgedState{Head: head, OpenViolations: open})
}

// Judged returns what the judge last judged on branch of top, or nil.
func (s *Store) Judged(top, branch string) *JudgedState {
	var st JudgedState
	if !s.readJSON(judgedName(top, branch), &st) {
		return nil
	}
	return &st
}

// JudgedPass reports whether the store records head of top as a passed push.
func (s *Store) JudgedPass(top, head string) bool {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return false
	}
	prefix := "judged-" + safe(top) + "-"
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), prefix) || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var st JudgedState
		if s.readJSON(e.Name(), &st) && st.Head == head && len(st.OpenViolations) == 0 {
			return true
		}
	}
	return false
}

// Refusal is a remembered refusal of a session's work on a branch of a
// repository.
type Refusal struct {
	At         int64       `json:"at"`
	Tree       string      `json:"tree"`
	Violations []Violation `json:"violations"`
}

func refusalName(session, top, branch string) string {
	return "last-fail-" + safe(session) + "-" + safe(top) + "-" + safe(branch) + ".json"
}

// RememberRefusal records a refusal and the HEAD it judged (tree).
func (s *Store) RememberRefusal(session, top, branch, tree string, violations []Violation) error {
	return s.writeJSON(refusalName(session, top, branch), Refusal{At: s.Now().UnixMilli(), Tree: tree, Violations: violations})
}

// Refusal returns the remembered refusal, or nil. It holds until the work
// passes, however long the fix takes.
func (s *Store) Refusal(session, top, branch string) *Refusal {
	var r Refusal
	if !s.readJSON(refusalName(session, top, branch), &r) {
		return nil
	}
	return &r
}

// ForgetRefusal removes the remembered refusal.
func (s *Store) ForgetRefusal(session, top, branch string) {
	os.Remove(s.path(refusalName(session, top, branch)))
}

// ForgetBranchRefusals removes every session's remembered refusal of branch
// of top.
func (s *Store) ForgetBranchRefusals(top, branch string) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	suffix := "-" + safe(top) + "-" + safe(branch) + ".json"
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "last-fail-") && strings.HasSuffix(e.Name(), suffix) {
			os.Remove(s.path(e.Name()))
		}
	}
}

// LastVerdict says which verdict last answered a session's change.
type LastVerdict struct {
	At         int64  `json:"at"`
	ContentKey string `json:"contentKey"`
	VerdictKey string `json:"verdictKey"`
}

func lastVerdictName(session, top string) string {
	return "last-verdict-" + safe(session) + "-" + safe(top) + ".json"
}

// LastVerdict returns the verdict that last answered this session's change in
// top, or nil.
func (s *Store) LastVerdict(session, top string) *LastVerdict {
	var v LastVerdict
	if !s.readJSON(lastVerdictName(session, top), &v) {
		return nil
	}
	return &v
}

// Settle records a verdict that was read: which verdict answered this change,
// the branch's judged HEAD (tree), and the refusal (or forgets it on a pass).
func (s *Store) Settle(session, top, branch, tree string, blocks []Violation, contentKey, verdictKey string) error {
	if contentKey != "" && verdictKey != "" {
		if err := s.writeJSON(lastVerdictName(session, top), LastVerdict{At: s.Now().UnixMilli(), ContentKey: contentKey, VerdictKey: verdictKey}); err != nil {
			return err
		}
	}
	if branch != "" {
		if err := s.RememberJudged(top, branch, tree, blocks); err != nil {
			return err
		}
	}
	if len(blocks) > 0 {
		return s.RememberRefusal(session, top, branch, tree, blocks)
	}
	s.ForgetRefusal(session, top, branch)
	return nil
}

func warningsName(session, top string) string {
	return "warnings-" + safe(session) + "-" + safe(top) + ".json"
}

// KeepWarnings keeps a passed push's warnings until the PostToolUse hook takes
// them.
func (s *Store) KeepWarnings(session, top string, warns []Violation) error {
	return s.writeJSON(warningsName(session, top), warns)
}

// TakeWarnings returns the kept warnings once; they are gone after.
func (s *Store) TakeWarnings(session, top string) []Violation {
	var warns []Violation
	if !s.readJSON(warningsName(session, top), &warns) {
		return nil
	}
	os.Remove(s.path(warningsName(session, top)))
	return warns
}

// FollowUp is a run after a refusal: the earlier violations and the delta
// since the refused HEAD.
type FollowUp struct {
	Violations []Violation `json:"violations"`
	DeltaFile  string      `json:"delta_file"`
}

// PlanFollowUp returns the follow-up of a remembered refusal, its delta (the
// refused HEAD to head, over paths) written; nil without a refusal. A delta
// git cannot make is a first run, its error returned for the log.
func (s *Store) PlanFollowUp(session, top, branch string, paths []string, key, head string) (*FollowUp, string) {
	r := s.Refusal(session, top, branch)
	if r == nil {
		return nil, ""
	}
	cmd := exec.Command("git", append([]string{"-C", top, "diff", r.Tree, head, "--"}, paths...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, msg
	}
	delta := s.path("delta-" + key + ".patch")
	if err := os.WriteFile(delta, []byte(NumberedDiff(out.String())), 0o644); err != nil {
		return nil, err.Error()
	}
	return &FollowUp{Violations: r.Violations, DeltaFile: delta}, ""
}

// Log appends one JSON line to the judge's log; a failure is ignored (the log
// is diagnostics only), but reported on stderr.
func (s *Store) Log(fields map[string]any) {
	fields["at"] = s.Now().UTC().Format(time.RFC3339)
	data, err := json.Marshal(fields)
	if err != nil {
		fmt.Fprintf(os.Stderr, "angry-bear judge: encoding log line: %v\n", err)
		return
	}
	if err := ensureDir(s.Dir); err != nil {
		fmt.Fprintf(os.Stderr, "angry-bear judge: creating state dir: %v\n", err)
		return
	}
	f, err := os.OpenFile(s.path("judge.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "angry-bear judge: opening log: %v\n", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		fmt.Fprintf(os.Stderr, "angry-bear judge: writing log: %v\n", err)
	}
}
