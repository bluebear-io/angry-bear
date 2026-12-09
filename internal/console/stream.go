package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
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

	mu           sync.Mutex
	clients      map[*client]struct{}
	watching     map[string]bool
	offsets      map[string]int64  // bytes already delivered; a missing file starts at 0
	runKeys      map[string]string // run id -> project key, once its run.json is read
	projectFiles map[string]string // project.json path -> last content seen
	config       string            // the machine config.json as last seen
	runsDir      string            // the judge runs dir config last resolved to
}

// message formats one SSE message.
func message(name string, v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encoding %s message: %w", name, err)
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
		offsets: map[string]int64{}, runKeys: map[string]string{}, projectFiles: map[string]string{},
	}
	h.mu.Lock()
	h.start()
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

func (h *hub) reposDir() string {
	return filepath.Join(h.s.opts.Home, ".angry-bear", "repos")
}

// start records what is on disk now, so only later changes are streamed, and
// watches it. Callers hold h.mu.
func (h *hub) start() {
	if info, err := os.Stat(h.s.eventsPath()); err == nil {
		h.offsets[h.s.eventsPath()] = info.Size()
	}
	h.projectFiles = h.readProjectFiles()
	h.config = h.readConfig()
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
	} else {
		h.runsDir = runsDir
		h.recordRuns(runsDir)
	}
	h.syncWatches()
}

func (h *hub) configPath() string {
	return engine.GlobalConfigPath(h.s.opts.Home)
}

// readConfig is the machine config.json, empty when it does not exist; an
// unreadable file keeps the last content seen.
func (h *hub) readConfig() string {
	data, err := os.ReadFile(h.configPath())
	if isNotExist(err) {
		return ""
	}
	if err != nil {
		slog.Error("reading machine config", "path", h.configPath(), "error", err)
		return h.config
	}
	return string(data)
}

// configChanged follows an edit of the machine config.json: the judge's state
// dir may have moved, and the skip list and settings change what every view
// shows. Runs already in a new state dir are not announced as new. Callers
// hold h.mu.
func (h *hub) configChanged() {
	cur := h.readConfig()
	if cur == h.config {
		return
	}
	h.config = cur
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
	} else if runsDir != h.runsDir {
		h.runsDir = runsDir
		h.recordRuns(runsDir)
	}
	h.syncWatches()
	h.send("projects", struct{}{})
}

// recordRuns marks every complete run on disk as announced and every run's
// events as delivered.
func (h *hub) recordRuns(runsDir string) {
	sc, err := h.s.newScope(filter{})
	if err != nil {
		slog.Error("resolving run projects", "error", err)
		return
	}
	metas, err := judge.ListRuns(runsDir)
	if err != nil {
		slog.Error("listing runs", "dir", runsDir, "error", err)
	}
	for _, m := range metas {
		h.runKeys[m.ID] = sc.runKey(m)
	}
	for _, dir := range subdirs(runsDir) {
		path := filepath.Join(dir, "events.jsonl")
		if info, err := os.Stat(path); err == nil {
			h.offsets[path] = info.Size()
		}
	}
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

// subdirs lists the directories directly inside dir.
func subdirs(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// syncWatches watches the event log's directory, the project registry and
// the judge runs dir, or each one's nearest existing ancestor until it
// appears, plus every project and run directory. Callers hold h.mu.
func (h *hub) syncWatches() {
	parents := []string{filepath.Dir(h.s.eventsPath()), h.reposDir()}
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
	} else {
		parents = append(parents, runsDir)
	}
	for range 16 {
		want := map[string]bool{}
		for _, d := range parents {
			want[nearestExisting(d)] = true
		}
		for _, d := range parents[1:] {
			for _, sub := range subdirs(d) {
				want[sub] = true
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
// the machine config, the event log, the project registry and new runs.
// Callers hold h.mu.
func (h *hub) scan() {
	h.configChanged()
	h.eventsChanged()
	h.projectsChanged()
	runsDir, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
		return
	}
	sc, err := h.s.newScope(filter{})
	if err != nil {
		slog.Error("resolving run projects", "error", err)
		return
	}
	for _, dir := range subdirs(runsDir) {
		h.runChanged(runsDir, filepath.Base(dir), sc)
	}
}

// react handles a change to one path. Callers hold h.mu.
func (h *hub) react(path string) {
	switch {
	case path == h.s.eventsPath():
		h.eventsChanged()
	case path == h.configPath():
		h.configChanged()
	case filepath.Dir(filepath.Dir(path)) == h.reposDir():
		if filepath.Base(path) == project.FileName {
			h.projectsChanged()
		}
	default:
		base := filepath.Base(path)
		if base != "run.json" && base != "events.jsonl" {
			return
		}
		runsDir, err := h.s.runsDir()
		if err != nil {
			slog.Error("resolving judge runs dir", "error", err)
			return
		}
		if filepath.Dir(filepath.Dir(path)) != runsDir {
			return
		}
		sc, err := h.s.newScope(filter{})
		if err != nil {
			slog.Error("resolving run projects", "error", err)
			return
		}
		h.runChanged(runsDir, filepath.Base(filepath.Dir(path)), sc)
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
	lines := h.newLines(h.s.eventsPath())
	if len(lines) == 0 {
		return
	}
	sc, err := h.s.newScope(filter{})
	if err != nil {
		slog.Error("resolving event projects", "error", err)
		return
	}
	sent := false
	for _, l := range lines {
		e, ok := events.Parse(string(l), 0)
		if !ok {
			continue
		}
		key := sc.eventKey(e.Project)
		if sc.skipped[key] {
			continue
		}
		h.send("event", toEventDTO(e, key))
		sent = true
	}
	if sent {
		h.send("anger", struct{}{})
	}
}

// readProjectFiles reads every project.json in the registry.
func (h *hub) readProjectFiles() map[string]string {
	paths, err := filepath.Glob(filepath.Join(h.reposDir(), "*", project.FileName))
	if err != nil {
		slog.Error("listing project files", "error", err)
		return map[string]string{}
	}
	out := make(map[string]string, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			slog.Warn("reading project file", "path", p, "error", err)
			continue
		}
		out[p] = string(data)
	}
	return out
}

// projectsChanged tells clients to refetch projects when a project.json was
// added, removed or rewritten since the last look.
func (h *hub) projectsChanged() {
	cur := h.readProjectFiles()
	if maps.Equal(cur, h.projectFiles) {
		return
	}
	h.projectFiles = cur
	h.send("projects", struct{}{})
}

func (h *hub) runChanged(runsDir, id string, sc *scope) {
	key, known := h.runKeys[id]
	if !known {
		// Until run.json is complete the run is not announced; the next write retries.
		run, err := readRunDTO(runsDir, id, sc)
		if err != nil {
			return
		}
		key = run.Project
		h.runKeys[id] = key
		if !sc.skipped[key] {
			h.send("run", run)
		}
	}
	lines := h.newLines(filepath.Join(runsDir, id, "events.jsonl"))
	if sc.skipped[key] {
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
		h.send("anger", struct{}{})
		// The run's summary changes with its verdict; listing views follow it.
		run, err := readRunDTO(runsDir, id, sc)
		if err != nil {
			slog.Error("reading judge run", "run", id, "error", err)
			return
		}
		h.send("run", run)
	}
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

// snapshot says whether the judge runs dir resolves; clients refetch
// everything else through the filtered endpoints.
func (h *hub) snapshot() ([]byte, error) {
	_, err := h.s.runsDir()
	if err != nil {
		slog.Error("resolving judge runs dir", "error", err)
	}
	return message("snapshot", map[string]bool{"runs_dir_ready": err == nil})
}

// join registers a client whose first message is a snapshot. Changes the
// watcher has not reported yet are broadcast first, so the deltas this client
// receives all come after its snapshot.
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
