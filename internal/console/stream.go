package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/fsnotify/fsnotify"
)

const (
	heartbeatEvery = 15 * time.Second
	clientBuffer   = 64
)

type client struct {
	ch chan []byte
}

// hub watches the files the hooks and the judge write and fans each change
// out to every connected stream. Everything below mu is guarded by it.
type hub struct {
	s       *Server
	watcher *fsnotify.Watcher
	done    chan struct{}
	stopped chan struct{} // closed when loop returns

	mu         sync.Mutex
	clients    map[*client]struct{}
	watching   map[string]bool
	offsets    map[string]int64 // bytes already delivered; a missing file starts at 0
	knownRuns  map[string]bool  // run id -> whether it belongs to the current project
	lastSkills []skillDTO
}

// message formats one SSE message.
func message(name string, v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "event: %s\ndata: %s\n\n", name, data), nil
}

func (s *Server) streamHub() (*hub, error) {
	s.hubMu.Lock()
	defer s.hubMu.Unlock()
	if s.hub != nil {
		return s.hub, nil
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("starting watcher: %w", err)
	}
	h := &hub{
		s: s, watcher: w, done: make(chan struct{}), stopped: make(chan struct{}),
		clients: map[*client]struct{}{}, watching: map[string]bool{},
		offsets: map[string]int64{}, knownRuns: map[string]bool{},
	}
	h.mu.Lock()
	h.retarget()
	h.mu.Unlock()
	go h.loop()
	s.hub = h
	return h, nil
}

// Close stops the live-update watcher, ending every open stream.
func (s *Server) Close() error {
	s.hubMu.Lock()
	h := s.hub
	s.hub = nil
	s.hubMu.Unlock()
	if h == nil {
		return nil
	}
	close(h.done)
	<-h.stopped
	return h.watcher.Close()
}

func (h *hub) loop() {
	defer close(h.stopped)
	for {
		select {
		case <-h.done:
			return
		case ev, ok := <-h.watcher.Events:
			if !ok {
				return
			}
			h.handle(ev)
		case err, ok := <-h.watcher.Errors:
			if !ok {
				return
			}
			slog.Error("watching files", "error", err)
		}
	}
}

// wantedDirs are the directories whose contents the stream reports.
func (h *hub) wantedDirs(runs string) []string {
	return []string{
		filepath.Dir(h.s.eventsPath()),
		h.s.project().StateDir,
		runs,
	}
}

// retarget re-points the watches and resets what is known about runs and
// offsets to what is on disk now. Callers hold h.mu.
func (h *hub) retarget() {
	h.offsets = map[string]int64{}
	h.knownRuns = map[string]bool{}
	if info, err := os.Stat(h.s.eventsPath()); err == nil {
		h.offsets[h.s.eventsPath()] = info.Size()
	}
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	runs, err := os.ReadDir(runsDir)
	if err != nil && !isNotExist(err) {
		slog.Error("listing runs", "error", err)
	}
	metas, err := judge.ListRuns(runsDir)
	if err != nil {
		slog.Error("listing runs", "error", err)
	}
	for _, m := range metas {
		h.knownRuns[m.ID] = m.Top == h.s.top()
	}
	for _, e := range runs {
		if !e.IsDir() {
			continue
		}
		if info, err := os.Stat(filepath.Join(runsDir, e.Name(), "events.jsonl")); err == nil {
			h.offsets[filepath.Join(runsDir, e.Name(), "events.jsonl")] = info.Size()
		}
	}
	h.lastSkills = skillDTOs(h.s.project())
	h.syncWatches()
}

// nearestExisting is dir, or its closest ancestor that exists.
func nearestExisting(dir string) string {
	for {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

// syncWatches watches each wanted directory, or its nearest existing
// ancestor until it appears, plus every run directory. Callers hold h.mu.
func (h *hub) syncWatches() {
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	for range 16 {
		want := map[string]bool{}
		for _, d := range h.wantedDirs(runsDir) {
			want[nearestExisting(d)] = true
		}
		if ents, err := os.ReadDir(runsDir); err == nil {
			for _, e := range ents {
				if e.IsDir() {
					want[filepath.Join(runsDir, e.Name())] = true
				}
			}
		}
		added := false
		for d := range want {
			if h.watching[d] {
				continue
			}
			if err := h.watcher.Add(d); err != nil {
				slog.Error("watching directory", "dir", d, "error", err)
				continue
			}
			h.watching[d] = true
			added = true
		}
		for d := range h.watching {
			if !want[d] {
				_ = h.watcher.Remove(d)
				delete(h.watching, d)
			}
		}
		if !added {
			return
		}
	}
}

func (h *hub) handle(ev fsnotify.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ev.Op&fsnotify.Create != 0 {
		h.syncWatches()
		h.scan()
		return
	}
	h.react(ev.Name)
}

// scan reads everything that changed without a notification reaching us:
// the event log, new runs and the loaded skills. Callers hold h.mu.
func (h *hub) scan() {
	h.react(h.s.eventsPath())
	h.skillsChanged()
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	ents, err := os.ReadDir(runsDir)
	if err != nil {
		return
	}
	for _, e := range ents {
		if e.IsDir() {
			h.runChanged(e.Name())
		}
	}
}

// react handles a change to one path. Callers hold h.mu.
func (h *hub) react(path string) {
	runs, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	switch {
	case path == h.s.eventsPath():
		h.eventsChanged()
	case filepath.Dir(path) == h.s.project().StateDir && strings.HasSuffix(path, ".json"):
		h.skillsChanged()
	case filepath.Dir(filepath.Dir(path)) == runs:
		if base := filepath.Base(path); base == "run.json" || base == "events.jsonl" {
			h.runChanged(filepath.Base(filepath.Dir(path)))
		}
	}
}

// newLines returns the complete lines appended to path since the last call.
func (h *hub) newLines(path string) [][]byte {
	info, err := os.Stat(path)
	if err != nil {
		delete(h.offsets, path)
		return nil
	}
	off := h.offsets[path]
	if info.Size() < off {
		off = 0
	}
	if info.Size() == off {
		h.offsets[path] = off
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		slog.Error("opening file", "path", path, "error", err)
		return nil
	}
	defer f.Close()
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		slog.Error("seeking file", "path", path, "error", err)
		return nil
	}
	data, err := io.ReadAll(f)
	if err != nil {
		slog.Error("reading file", "path", path, "error", err)
		return nil
	}
	end := bytes.LastIndexByte(data, '\n') + 1
	h.offsets[path] = off + int64(end)
	var lines [][]byte
	for _, l := range bytes.Split(data[:end], []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			lines = append(lines, l)
		}
	}
	return lines
}

func (h *hub) eventsChanged() {
	sent := false
	for _, l := range h.newLines(h.s.eventsPath()) {
		e, ok := events.Parse(string(l), 0)
		if !ok {
			continue
		}
		h.send("event", toEventDTO(e))
		sent = true
	}
	if sent {
		h.sendAnger()
	}
}

func (h *hub) skillsChanged() {
	cur := skillDTOs(h.s.project())
	if reflect.DeepEqual(cur, h.lastSkills) {
		return
	}
	h.lastSkills = cur
	h.send("skills", cur)
}

func (h *hub) runChanged(id string) {
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	dir := filepath.Join(runsDir, id)
	ours, known := h.knownRuns[id]
	if !known {
		// Until run.json is complete the run is not announced; the next write retries.
		run, err := h.s.readRunDTO(id)
		if err != nil {
			return
		}
		ours = run.Top == h.s.top()
		h.knownRuns[id] = ours
		if ours {
			h.send("run", run)
		}
	}
	lines := h.newLines(filepath.Join(dir, "events.jsonl"))
	if !ours {
		return
	}
	verdict := false
	for _, l := range lines {
		var e judge.RunEvent
		if err := json.Unmarshal(l, &e); err != nil {
			slog.Warn("skipping malformed run event", "run", id, "error", err)
			continue
		}
		h.send("run_event", map[string]any{"run_id": id, "event": e})
		verdict = verdict || e.Type == judge.EventVerdict
	}
	if verdict {
		h.sendAnger()
		// The run's summary changes with its verdict; listing views follow it.
		h.sendRun(id)
	}
}

func (h *hub) sendRun(id string) {
	run, err := h.s.readRunDTO(id)
	if err != nil {
		slog.Error("reading judge run", "run", id, "error", err)
		return
	}
	h.send("run", run)
}

// currentFilter selects the current project until the stream follows the
// console's filters.
func (s *Server) currentFilter() filter {
	return filter{projects: map[string]bool{project.KeyOf(s.top()): true}, agents: map[string]bool{}}
}

func (h *hub) sendAnger() {
	a, err := h.s.computeAnger(h.s.currentFilter())
	if err != nil {
		slog.Error("computing anger", "error", err)
		return
	}
	h.send("anger", a)
}

func (h *hub) send(name string, v any) {
	msg, err := message(name, v)
	if err != nil {
		slog.Error("encoding stream message", "event", name, "error", err)
		return
	}
	h.broadcast(msg)
}

// broadcast never blocks: a client whose buffer is full is dropped.
func (h *hub) broadcast(msg []byte) {
	for c := range h.clients {
		select {
		case c.ch <- msg:
		default:
			delete(h.clients, c)
			close(c.ch)
		}
	}
}

func (h *hub) snapshot() ([]byte, error) {
	evs, err := h.s.eventDTOs(filter{}, defaultEventLimit)
	if err != nil {
		return nil, fmt.Errorf("reading events: %w", err)
	}
	runs, err := h.s.runList(h.s.currentFilter())
	if err != nil {
		return nil, fmt.Errorf("listing judge runs: %w", err)
	}
	a, err := h.s.computeAnger(h.s.currentFilter())
	if err != nil {
		return nil, err
	}
	return message("snapshot", map[string]any{
		"skills": skillDTOs(h.s.project()), "events": evs, "runs": runs, "anger": a,
	})
}

// join registers a client whose first message is a snapshot. Anything the
// watcher has not reported yet is read first, so the snapshot and the deltas
// that follow neither overlap nor leave a gap.
func (h *hub) join() (*client, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.scan()
	snap, err := h.snapshot()
	if err != nil {
		return nil, err
	}
	c := &client{ch: make(chan []byte, clientBuffer)}
	c.ch <- snap
	h.clients[c] = struct{}{}
	return c, nil
}

func (h *hub) leave(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	h, err := s.streamHub()
	if err != nil {
		serverError(w, "starting stream", err)
		return
	}
	c, err := h.join()
	if err != nil {
		serverError(w, "building snapshot", err)
		return
	}
	defer h.leave(c)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	tick := time.NewTicker(heartbeatEvery)
	defer tick.Stop()
	for {
		var out []byte
		select {
		case <-r.Context().Done():
			return
		case <-h.done:
			return
		case <-tick.C:
			out = []byte(": ping\n\n")
		case msg, ok := <-c.ch:
			if !ok {
				return
			}
			out = msg
		}
		if _, err := w.Write(out); err != nil {
			return
		}
		flusher.Flush()
	}
}
