package console

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/project"
)

type sseMessage struct {
	name string
	data json.RawMessage
}

type sseClient struct {
	msgs   chan sseMessage
	cancel context.CancelFunc
}

func connectStream(t *testing.T, s *Server) *sseClient {
	t.Helper()
	srv := httptest.NewServer(s.Handler())
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "127.0.0.1:4321"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type = %q", ct)
	}
	c := &sseClient{msgs: make(chan sseMessage, 64), cancel: cancel}
	go func() {
		defer close(c.msgs)
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(nil, 16<<20)
		var cur sseMessage
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				cur.name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				cur.data = json.RawMessage(strings.TrimPrefix(line, "data: "))
			case line == "" && cur.name != "":
				c.msgs <- cur
				cur = sseMessage{}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		resp.Body.Close()
		srv.Close()
		_ = s.Close()
	})
	return c
}

func (c *sseClient) next(t *testing.T) sseMessage {
	t.Helper()
	select {
	case m, ok := <-c.msgs:
		if !ok {
			t.Fatal("stream closed")
		}
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no message within 2s")
	}
	return sseMessage{}
}

func (c *sseClient) expect(t *testing.T, name string) json.RawMessage {
	t.Helper()
	m := c.next(t)
	if m.name != name {
		t.Fatalf("got %q (%s), want %q", m.name, m.data, name)
	}
	return m.data
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

const blockLine = "2026-01-02T03:04:05Z | proj | claude | abcd | Edit | /a.go | BLOCK | go\n"

func TestStreamSendsSnapshotFirst(t *testing.T) {
	s, home := newTestServer(t, nil)
	appendTo(t, events.LogPath(home), blockLine)
	c := connectStream(t, s)
	var snap map[string]any
	if err := json.Unmarshal(c.expect(t, "snapshot"), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap) != 1 || snap["runs_dir_ready"] != true {
		t.Fatalf("snapshot got %v, want only runs_dir_ready true", snap)
	}
}

func TestStreamPushesNewEventLine(t *testing.T) {
	s, home := newTestServer(t, nil)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, events.LogPath(home), blockLine)
	var ev eventDTO
	if err := json.Unmarshal(c.expect(t, "event"), &ev); err != nil {
		t.Fatal(err)
	}
	if !ev.Block || ev.Skill != "go" || ev.Key != "proj" {
		t.Fatalf("event got %+v, want a go block of key proj", ev)
	}
	c.expect(t, "anger")
}

func TestStreamWaitsForCompleteLine(t *testing.T) {
	s, home := newTestServer(t, nil)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	half := blockLine[:30]
	appendTo(t, events.LogPath(home), half)
	select {
	case m := <-c.msgs:
		t.Fatalf("partial line produced %q", m.name)
	case <-time.After(300 * time.Millisecond):
	}
	appendTo(t, events.LogPath(home), blockLine[30:])
	c.expect(t, "event")
}

func TestStreamResetsOffsetWhenLogShrinks(t *testing.T) {
	s, home := newTestServer(t, nil)
	appendTo(t, events.LogPath(home), blockLine+blockLine)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	if err := os.WriteFile(events.LogPath(home), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	appendTo(t, events.LogPath(home), blockLine)
	c.expect(t, "event")
}

func TestStreamPushesRunEvents(t *testing.T) {
	s, _ := newTestServer(t, nil)
	runDir := filepath.Join(mustRunsDir(t, s), "r1")
	appendTo(t, filepath.Join(runDir, "events.jsonl"), "")
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON("r1"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, filepath.Join(runDir, "events.jsonl"), `{"type":"finding","summary":"bad"}`+"\n")
	var re struct {
		RunID string `json:"run_id"`
		Event struct {
			Type string `json:"type"`
		} `json:"event"`
	}
	if err := json.Unmarshal(c.expect(t, "run_event"), &re); err != nil {
		t.Fatal(err)
	}
	if re.RunID != "r1" || re.Event.Type != "finding" {
		t.Fatalf("run_event = %+v", re)
	}
}

func TestStreamAngerFollowsVerdict(t *testing.T) {
	s, _ := newTestServer(t, nil)
	runDir := filepath.Join(mustRunsDir(t, s), "r1")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON("r1"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, filepath.Join(runDir, "events.jsonl"), `{"type":"verdict","verdict":{"pass":true}}`+"\n")
	c.expect(t, "run_event")
	c.expect(t, "anger")
}

func TestStreamWatchesStateDirCreatedLater(t *testing.T) {
	s, _ := newTestServer(t, nil)
	if _, err := os.Stat(mustRunsDir(t, s)); err == nil {
		t.Fatal("runs dir should not exist yet")
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	runDir := filepath.Join(mustRunsDir(t, s), "r1")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON("r1"), 0o644); err != nil {
		t.Fatal(err)
	}
	var meta struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(c.expect(t, "run"), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.ID != "r1" {
		t.Fatalf("run = %+v", meta)
	}
	appendTo(t, filepath.Join(runDir, "events.jsonl"), `{"type":"finding"}`+"\n")
	c.expect(t, "run_event")
}

func TestStreamFollowsTheJudgeStateDir(t *testing.T) {
	s, home := newTestServer(t, nil)
	stateDir := filepath.Join(t.TempDir(), "judge-state")
	oldRun := filepath.Join(stateDir, "runs", "old")
	if err := os.MkdirAll(oldRun, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldRun, "run.json"), runJSON("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")

	err := engine.UpdateGlobalFile(home, func(cfg map[string]any) {
		cfg["judge"] = map[string]any{"state_dir": stateDir}
	})
	if err != nil {
		t.Fatal(err)
	}
	c.expect(t, "projects")

	runDir := filepath.Join(stateDir, "runs", "r1")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON("r1"), 0o644); err != nil {
		t.Fatal(err)
	}
	var meta struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(c.expect(t, "run"), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.ID != "r1" {
		t.Fatalf("got run %q, want r1: runs already in the new state dir are not new", meta.ID)
	}
}

func TestStreamSendsProjectsOnSkip(t *testing.T) {
	s, home := newTestServer(t, nil)
	_, key := recordRepo(t, home)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	rec := do(t, s, "PUT", "/api/projects/skip", `{"key":`+jsonString(key)+`,"skipped":true}`, authed)
	if rec.Code != 200 {
		t.Fatalf("PUT skip = %d: %s", rec.Code, rec.Body)
	}
	c.expect(t, "projects")
}

func TestStreamSendsProjectsOnRecord(t *testing.T) {
	s, home := newTestServer(t, nil)
	existing := t.TempDir()
	now := time.Now()
	cases := []struct {
		name string
		root string
		at   time.Time
	}{
		{"first project creates the registry", existing, now},
		{"a recorded project is updated", existing, now.Add(2 * time.Minute)},
		{"another project joins", t.TempDir(), now},
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	for _, tc := range cases {
		if err := project.Record(home, project.KeyOf(tc.root), tc.root, "claude", tc.at); err != nil {
			t.Fatal(err)
		}
		if m := c.next(t); m.name != "projects" {
			t.Fatalf("%s: got %q (%s), want projects", tc.name, m.name, m.data)
		}
	}
}

func TestStreamQuietOnHookWithinAMinute(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := t.TempDir()
	now := time.Now()
	if err := project.Record(home, project.KeyOf(root), root, "claude", now); err != nil {
		t.Fatal(err)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	if err := project.Record(home, project.KeyOf(root), root, "claude", now.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-c.msgs:
		t.Fatalf("got %q (%s), want no message", m.name, m.data)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestStreamReportsProjectsWithBrokenConfig(t *testing.T) {
	s, home := newTestServer(t, nil)
	appendTo(t, filepath.Join(home, ".angry-bear", "config.json"), "{not json")
	c := connectStream(t, s)
	var snap struct {
		RunsDirReady bool `json:"runs_dir_ready"`
	}
	if err := json.Unmarshal(c.expect(t, "snapshot"), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.RunsDirReady {
		t.Fatal("runs_dir_ready got true, want false with a malformed config.json")
	}
	root := t.TempDir()
	if err := project.Record(home, project.KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatal(err)
	}
	c.expect(t, "projects")
}

func jsonString(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestSnapshotIgnoresHalfWrittenLine(t *testing.T) {
	s, home := newTestServer(t, nil)
	appendTo(t, events.LogPath(home), blockLine+blockLine[:len(blockLine)-4])
	evs, err := s.eventDTOs(filter{}, defaultEventLimit)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 {
		t.Fatalf("got %d events, want 1 (half-written line must not parse)", len(evs))
	}
}

func TestCloseWaitsForWatcherLoop(t *testing.T) {
	s, _ := newTestServer(t, nil)
	h, err := s.streamHub()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-h.stopped:
	default:
		t.Fatal("Close returned before the watcher loop exited")
	}
}

const testTop = "/some/repo"

func runJSON(id string) []byte {
	return []byte(`{"id":` + jsonString(id) + `,"top":` + jsonString(testTop) + `}`)
}

func writeRunOf(t *testing.T, s *Server, id, top string) string {
	t.Helper()
	runDir := filepath.Join(mustRunsDir(t, s), id)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	meta := `{"id":` + jsonString(id) + `,"top":` + jsonString(top) + `,"started":"` + time.Now().UTC().Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	return runDir
}

func TestStreamSkipsSkippedProjectsRuns(t *testing.T) {
	s, home := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	if err := engine.SetSkipped(home, keyB, true); err != nil {
		t.Fatal(err)
	}
	skippedBefore := writeRunOf(t, s, "skipped-1", keyB)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, filepath.Join(skippedBefore, "events.jsonl"), `{"type":"finding"}`+"\n")
	skippedAfter := writeRunOf(t, s, "skipped-2", keyB)
	appendTo(t, filepath.Join(skippedAfter, "events.jsonl"), `{"type":"finding"}`+"\n")
	kept := writeRunOf(t, s, "kept", keyA)
	appendTo(t, filepath.Join(kept, "events.jsonl"), `{"type":"finding"}`+"\n")
	var run runDTO
	if err := json.Unmarshal(c.expect(t, "run"), &run); err != nil {
		t.Fatal(err)
	}
	if run.ID != "kept" || run.Project != keyA {
		t.Fatalf("run got %s of %s, want kept of %s", run.ID, run.Project, keyA)
	}
	var re struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal(c.expect(t, "run_event"), &re); err != nil {
		t.Fatal(err)
	}
	if re.RunID != "kept" {
		t.Fatalf("run_event got %s, want kept", re.RunID)
	}
}

func mustRunsDir(t *testing.T, s *Server) string {
	t.Helper()
	dir, err := s.runsDir()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
