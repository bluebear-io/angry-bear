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

	"github.com/bluebear-io/angry-bear/internal/events"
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
	s, home, _ := newTestServer(t, nil)
	appendTo(t, events.LogPath(home), blockLine)
	c := connectStream(t, s)
	var snap struct {
		Skills []json.RawMessage `json:"skills"`
		Events []eventDTO        `json:"events"`
		Runs   []json.RawMessage `json:"runs"`
		Anger  angerDTO          `json:"anger"`
	}
	if err := json.Unmarshal(c.expect(t, "snapshot"), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Events) != 1 || snap.Skills == nil || snap.Runs == nil {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestStreamPushesNewEventLine(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, events.LogPath(home), blockLine)
	var ev eventDTO
	if err := json.Unmarshal(c.expect(t, "event"), &ev); err != nil {
		t.Fatal(err)
	}
	if !ev.Block || ev.Skill != "go" {
		t.Fatalf("event = %+v", ev)
	}
	c.expect(t, "anger")
}

func TestStreamWaitsForCompleteLine(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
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
	s, home, _ := newTestServer(t, nil)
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
	s, _, _ := newTestServer(t, nil)
	runDir := filepath.Join(s.runsDir(), "r1")
	appendTo(t, filepath.Join(runDir, "events.jsonl"), "")
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON(s, "r1"), 0o644); err != nil {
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
	s, _, _ := newTestServer(t, nil)
	runDir := filepath.Join(s.runsDir(), "r1")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON(s, "r1"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	appendTo(t, filepath.Join(runDir, "events.jsonl"), `{"type":"verdict","verdict":{"pass":true}}`+"\n")
	c.expect(t, "run_event")
	c.expect(t, "anger")
}

func TestStreamWatchesStateDirCreatedLater(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	if _, err := os.Stat(s.runsDir()); err == nil {
		t.Fatal("runs dir should not exist yet")
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	runDir := filepath.Join(s.runsDir(), "r1")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), runJSON(s, "r1"), 0o644); err != nil {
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

func TestStreamPushesLoadedSkills(t *testing.T) {
	s, _, root := newTestServer(t, nil)
	skillDir := filepath.Join(root, ".claude", "skills", "git")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: git\ndescription: d\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s, "POST", "/api/projects/select", `{"root":`+jsonString(root)+`}`, authed); rec.Code != http.StatusOK {
		t.Fatalf("select = %d %s", rec.Code, rec.Body)
	}
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	stateDir := s.project().StateDir
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "s1.json"), []byte(`{"session_id":"s1","agent":"claude","invoked_skills":["git"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var skills []skillDTO
	if err := json.Unmarshal(c.expect(t, "skills"), &skills); err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || len(skills[0].LoadedBy) != 1 {
		t.Fatalf("skills = %+v", skills)
	}
}

func TestStreamSelectProjectSendsFreshSnapshot(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	other := t.TempDir()
	rec := do(t, s, "POST", "/api/projects/select", `{"root":`+jsonString(other)+`}`, authed)
	if rec.Code != http.StatusOK {
		t.Fatalf("select = %d %s", rec.Code, rec.Body)
	}
	c.expect(t, "snapshot")
}

func jsonString(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestSnapshotIgnoresHalfWrittenLine(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	appendTo(t, events.LogPath(home), blockLine+blockLine[:len(blockLine)-4])
	evs, err := s.eventDTOs(defaultEventLimit)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 {
		t.Fatalf("got %d events, want 1 (half-written line must not parse)", len(evs))
	}
}

func TestCloseWaitsForWatcherLoop(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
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

func runJSON(s *Server, id string) []byte {
	return []byte(`{"id":` + jsonString(id) + `,"top":` + jsonString(s.top()) + `}`)
}

func writeRunOf(t *testing.T, s *Server, id, top string) string {
	t.Helper()
	runDir := filepath.Join(s.runsDir(), id)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	meta := `{"id":` + jsonString(id) + `,"top":` + jsonString(top) + `}`
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	return runDir
}

func TestRunsListOnlyTheCurrentProject(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	writeRunOf(t, s, "mine", s.top())
	writeRunOf(t, s, "theirs", "/some/other/repo")
	runs, err := s.runList()
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].ID != "mine" {
		t.Fatalf("runs = %+v, want only mine", runs)
	}
}

func TestStreamSkipsOtherProjectsRuns(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	theirsBefore := writeRunOf(t, s, "theirs-1", "/some/other/repo")
	c := connectStream(t, s)
	var snap struct {
		Runs []runDTO `json:"runs"`
	}
	if err := json.Unmarshal(c.expect(t, "snapshot"), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Runs) != 0 {
		t.Fatalf("snapshot runs = %+v, want none", snap.Runs)
	}
	appendTo(t, filepath.Join(theirsBefore, "events.jsonl"), `{"type":"finding"}`+"\n")
	theirsAfter := writeRunOf(t, s, "theirs-2", "/some/other/repo")
	appendTo(t, filepath.Join(theirsAfter, "events.jsonl"), `{"type":"finding"}`+"\n")
	mine := writeRunOf(t, s, "mine", s.top())
	appendTo(t, filepath.Join(mine, "events.jsonl"), `{"type":"finding"}`+"\n")
	var run runDTO
	if err := json.Unmarshal(c.expect(t, "run"), &run); err != nil {
		t.Fatal(err)
	}
	if run.ID != "mine" {
		t.Fatalf("run = %s, want mine", run.ID)
	}
	var re struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal(c.expect(t, "run_event"), &re); err != nil {
		t.Fatal(err)
	}
	if re.RunID != "mine" {
		t.Fatalf("run_event of %s, want mine", re.RunID)
	}
}
