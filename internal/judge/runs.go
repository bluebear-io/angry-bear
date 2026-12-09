package judge

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"
)

// KeepRuns is how many recorded runs a state dir keeps.
const KeepRuns = 50

// Run event types.
const (
	EventCheckerStarted = "checker_started"
	EventToolUse        = "tool_use"
	EventText           = "text"
	EventFinding        = "finding"
	EventCheckerDone    = "checker_done"
	EventParentStarted  = "parent_started"
	EventVerdict        = "verdict"
)

// RunMeta describes one recorded judge run.
type RunMeta struct {
	ID  string `json:"id"`
	Top string `json:"top"`
	// Project is the project key of Top; empty in runs recorded before it was.
	Project  string    `json:"project,omitempty"`
	Branch   string    `json:"branch"`
	Session  string    `json:"session"`
	Started  time.Time `json:"started"`
	Checkers []Checker `json:"checkers"`
	// The models and effort levels of the checkers and the parent judge; empty
	// in runs recorded before they were.
	CheckerModel  string `json:"checker_model,omitempty"`
	ParentModel   string `json:"parent_model,omitempty"`
	CheckerEffort string `json:"checker_effort,omitempty"`
	ParentEffort  string `json:"parent_effort,omitempty"`
	// ContextMissing are the picked context files the root judge did not find.
	ContextMissing []string `json:"context_missing,omitempty"`
	// RootOnly is a run with no checkers: the parent judged the push against
	// the instruction files alone.
	RootOnly bool `json:"root_only"`
	// SkippedFiles are the generated, lock and vendored files a root-only run
	// did not judge.
	SkippedFiles []string `json:"skipped_files,omitempty"`
	// Override is set on a push let through with the override option: no
	// checker ran.
	Override *Override `json:"override,omitempty"`
}

// Override is a push let through the judge with the override push option.
type Override struct {
	Command string `json:"command"`
	// Violations is how many violations of an open refusal of the branch the
	// push let through.
	Violations int `json:"violations"`
}

// RecordOverride records an overridden push as a run of its own under dir
// (the runs directory) and prunes old runs.
func RecordOverride(dir string, meta RunMeta) error {
	runDir := filepath.Join(dir, meta.ID)
	err := os.MkdirAll(runDir, 0o755)
	if err != nil {
		return fmt.Errorf("creating run dir: %w", err)
	}
	data, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("encoding run: %w", err)
	}
	err = os.WriteFile(filepath.Join(runDir, "run.json"), data, 0o644)
	if err != nil {
		return fmt.Errorf("writing run: %w", err)
	}
	err = PruneRuns(dir, KeepRuns)
	if err != nil {
		return fmt.Errorf("pruning runs: %w", err)
	}
	return nil
}

// RunEvent is one step of a run.
type RunEvent struct {
	Type    string    `json:"type"`
	At      time.Time `json:"at"`
	Checker string    `json:"checker,omitempty"`
	// CheckerIndex is the checker's index in RunMeta.Checkers, which tells
	// apart checkers that share an aspect name. Unset for the parent judge
	// and the verdict.
	CheckerIndex *int   `json:"checker_index,omitempty"`
	Tool         string `json:"tool,omitempty"`
	Path         string `json:"path,omitempty"`
	Text         string `json:"text,omitempty"`
	File         string `json:"file,omitempty"`
	Line         int    `json:"line,omitempty"`
	Severity     string `json:"severity,omitempty"`
	Summary      string `json:"summary,omitempty"`
	// Cost is a checker_done's session cost, or on the verdict the run's
	// total: every checker plus the parent judge when it ran.
	Cost    float64 `json:"cost,omitempty"`
	Seconds int     `json:"seconds,omitempty"`
	// Failed marks a checker_done whose session gave no readable verdict.
	Failed  bool     `json:"failed,omitempty"`
	Reason  string   `json:"reason,omitempty"`
	Verdict *Verdict `json:"verdict,omitempty"`
}

// NewRunID returns a sortable, unique run id.
func NewRunID(now time.Time) (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("run id: %w", err)
	}
	return now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b), nil
}

// Recorder appends a run's events to runs/<id>/events.jsonl. A recorder that
// failed to start, or later fails to write, logs and drops events: recording
// never affects the judge.
type Recorder struct {
	mu    sync.Mutex
	path  string
	store *Store
	off   bool
}

// NewRecorder creates the run directory under dir (the runs directory),
// keeps each checker's patch in it, writes run.json and prunes old runs.
func NewRecorder(dir string, meta RunMeta, store *Store) *Recorder {
	r := &Recorder{store: store}
	runDir := filepath.Join(dir, meta.ID)
	r.path = filepath.Join(runDir, "events.jsonl")
	err := os.MkdirAll(runDir, 0o755)
	if err == nil {
		meta.Checkers = r.keepPatches(runDir, meta.Checkers)
	}
	var data []byte
	if err == nil {
		data, err = json.Marshal(meta)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(runDir, "run.json"), data, 0o644)
	}
	if err != nil {
		r.off = true
		r.logErr("starting run record", err)
		return r
	}
	if err := PruneRuns(dir, KeepRuns); err != nil {
		r.logErr("pruning runs", err)
	}
	return r
}

// keepPatches copies each checker's patch into runDir and returns the
// checkers naming their copy. A patch that cannot be copied is logged and
// the run shows that checker without its diff.
func (r *Recorder) keepPatches(runDir string, checkers []Checker) []Checker {
	kept := slices.Clone(checkers)
	for i := range kept {
		c := &kept[i]
		if c.DiffFile == "" {
			continue
		}
		name := fmt.Sprintf("checker-%d.patch", i)
		data, err := os.ReadFile(c.DiffFile)
		if err == nil {
			err = os.WriteFile(filepath.Join(runDir, name), data, 0o644)
		}
		if err != nil {
			r.logErr("keeping checker patch", err)
			continue
		}
		c.Patch = name
	}
	return kept
}

func (r *Recorder) logErr(what string, err error) {
	r.store.Log(map[string]any{"error": what + ": " + err.Error()})
}

// Emit appends one event. It is safe for concurrent use, and a nil recorder
// drops the event.
func (r *Recorder) Emit(ev RunEvent) {
	if r == nil {
		return
	}
	if ev.At.IsZero() {
		ev.At = time.Now().UTC()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.off {
		return
	}
	data, err := json.Marshal(ev)
	if err == nil {
		err = appendLine(r.path, append(data, '\n'))
	}
	if err != nil {
		r.off = true
		r.logErr("recording event", err)
	}
}

func appendLine(path string, line []byte) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func readMeta(dir, id string) (RunMeta, error) {
	var m RunMeta
	data, err := os.ReadFile(filepath.Join(dir, id, "run.json"))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("parsing run %s: %w", id, err)
	}
	return m, nil
}

// ListRuns returns the recorded runs, newest first. Directories without a
// readable run.json are skipped.
func ListRuns(dir string) ([]RunMeta, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var runs []RunMeta
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if m, err := readMeta(dir, e.Name()); err == nil {
			runs = append(runs, m)
		}
	}
	sort.Slice(runs, func(i, j int) bool {
		if !runs[i].Started.Equal(runs[j].Started) {
			return runs[i].Started.After(runs[j].Started)
		}
		return runs[i].ID > runs[j].ID
	})
	return runs, nil
}

// ReadRun returns a run and its events. A last line cut short by a run still
// writing is skipped.
func ReadRun(dir, id string) (RunMeta, []RunEvent, error) {
	meta, err := readMeta(dir, id)
	if err != nil {
		return RunMeta{}, nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, id, "events.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return meta, nil, nil
	}
	if err != nil {
		return RunMeta{}, nil, err
	}
	var events []RunEvent
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, 16<<20)
	var lines [][]byte
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) > 0 {
			lines = append(lines, append([]byte(nil), sc.Bytes()...))
		}
	}
	if err := sc.Err(); err != nil {
		return RunMeta{}, nil, err
	}
	for i, line := range lines {
		var ev RunEvent
		if err := json.Unmarshal(line, &ev); err != nil {
			if i == len(lines)-1 {
				break
			}
			return RunMeta{}, nil, fmt.Errorf("run %s event %d: %w", id, i+1, err)
		}
		events = append(events, ev)
	}
	return meta, events, nil
}

// PruneRuns removes all but the keep newest runs. Only directories holding a
// run.json are runs; others are left alone.
func PruneRuns(dir string, keep int) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var ids []string
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "run.json")); err == nil {
			ids = append(ids, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	for i := keep; i < len(ids); i++ {
		if err := os.RemoveAll(filepath.Join(dir, ids[i])); err != nil {
			return err
		}
	}
	return nil
}
