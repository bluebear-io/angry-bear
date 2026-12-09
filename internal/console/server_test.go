package console

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/project"
)

const (
	testToken  = "tok"
	testOrigin = "http://127.0.0.1:4321"
)

func newTestServer(t *testing.T, dist fstest.MapFS) (*Server, string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := t.TempDir()
	s, err := New(Options{Home: home, Root: root, Token: testToken, Origin: testOrigin, Dist: dist,
		HookHealth: func() map[string]bool { return map[string]bool{"claude": true} }})
	if err != nil {
		t.Fatal(err)
	}
	return s, home, root
}

func do(t *testing.T, s *Server, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:4321"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

var authed = map[string]string{"X-Angry-Bear-Token": testToken, "Origin": testOrigin}

const ruleJSON = `{"destination":"machine","rule":{"tool":"Edit","path":"**/*.go","skill":"go-standards","agent":"*"}}`

func TestMutationNeedsToken(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	rec := do(t, s, "POST", "/api/rules", ruleJSON, map[string]string{"Origin": testOrigin})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestMutationRejectsForeignOrigin(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	rec := do(t, s, "POST", "/api/rules", ruleJSON,
		map[string]string{"X-Angry-Bear-Token": testToken, "Origin": "https://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestMutationAcceptsLocalhostOrigin(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	for origin, want := range map[string]int{
		"http://127.0.0.1:4321":  http.StatusOK,
		"http://localhost:4321":  http.StatusOK,
		"http://localhost:9999":  http.StatusForbidden,
		"https://localhost:4321": http.StatusForbidden,
	} {
		rec := do(t, s, "DELETE", "/api/events", "", map[string]string{"X-Angry-Bear-Token": testToken, "Origin": origin})
		if rec.Code != want {
			t.Errorf("Origin %s = %d, want %d", origin, rec.Code, want)
		}
	}
}

func TestRulesRoundTrip(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	rec := do(t, s, "POST", "/api/rules", ruleJSON, authed)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status = %d: %s", rec.Code, rec.Body)
	}
	rec = do(t, s, "GET", "/api/rules", "", nil)
	var got struct {
		Data []struct {
			Index int    `json:"index"`
			Skill string `json:"skill"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 1 || got.Data[0].Skill != "go-standards" {
		t.Fatalf("rules = %+v", got.Data)
	}
	p := s.project()
	data, err := os.ReadFile(p.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg engine.Config
	if err := json.Unmarshal(data, &cfg); err != nil || len(cfg.Tools) != 1 {
		t.Fatalf("config on disk = %s (%v)", data, err)
	}

	rec = do(t, s, "PUT", "/api/rules/0", `{"destination":"machine","rule":{"tool":"Write","path":"**","skill":"x","agent":"*"}}`, authed)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", rec.Code, rec.Body)
	}
	if got := s.project().Config.Tools[0].Tool; got != "Write" {
		t.Fatalf("tool after PUT = %q", got)
	}
	if rec = do(t, s, "DELETE", "/api/rules/5", `{"destination":"machine"}`, authed); rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE out of range = %d, want 404", rec.Code)
	}
	if rec = do(t, s, "DELETE", "/api/rules/0", `{"destination":"machine"}`, authed); rec.Code != http.StatusOK {
		t.Fatalf("DELETE status = %d: %s", rec.Code, rec.Body)
	}
	if n := len(s.project().Config.Tools); n != 0 {
		t.Fatalf("rules after DELETE = %d", n)
	}
}

func TestRunsEmptyWhenJudgeNeverRan(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	rec := do(t, s, "GET", "/api/judge/runs", "", nil)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":[]}` {
		t.Fatalf("got %d %q", rec.Code, rec.Body)
	}
}

func TestRunRejectsPathTraversal(t *testing.T) {
	s, _, _ := newTestServer(t, nil)
	rec := do(t, s, "GET", "/api/judge/runs/..%2F..", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestEventsReadAndClear(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	dir := filepath.Join(home, ".angry-bear")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := time.Now().UTC().Format(time.RFC3339) + " | proj | claude | abcd | Edit | main.go | BLOCK | go-standards\n"
	if err := os.WriteFile(filepath.Join(dir, "events.log"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, "GET", "/api/events?limit=10", "", nil)
	if !strings.Contains(rec.Body.String(), `"skill":"go-standards"`) {
		t.Fatalf("events body = %s", rec.Body)
	}
	if rec = do(t, s, "DELETE", "/api/events", "", authed); rec.Code != http.StatusOK {
		t.Fatalf("DELETE status = %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(dir, "events.log")); !os.IsNotExist(err) {
		t.Fatalf("events.log still there: %v", err)
	}
	rec = do(t, s, "GET", "/api/events", "", nil)
	if strings.TrimSpace(rec.Body.String()) != `{"data":[]}` {
		t.Fatalf("after clear = %s", rec.Body)
	}
}

func TestClientRouteServesIndex(t *testing.T) {
	dist := fstest.MapFS{
		"index.html":    {Data: []byte("<html>console</html>")},
		"assets/app.js": {Data: []byte("js")},
	}
	s, _, _ := newTestServer(t, dist)
	rec := do(t, s, "GET", "/judge/abc", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "console") {
		t.Fatalf("got %d %q", rec.Code, rec.Body)
	}
	if rec = do(t, s, "GET", "/assets/app.js", "", nil); rec.Body.String() != "js" {
		t.Fatalf("asset body = %q", rec.Body)
	}
	if rec = do(t, s, "GET", "/assets/missing.js", "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset = %d", rec.Code)
	}
	if rec = do(t, s, "GET", "/api/nope", "", nil); rec.Code != http.StatusNotFound ||
		!strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("unknown api = %d %q", rec.Code, rec.Body)
	}
}

func TestMissingBuildIs404(t *testing.T) {
	s, _, _ := newTestServer(t, fstest.MapFS{".gitkeep": {}})
	rec := do(t, s, "GET", "/", "", nil)
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != http.StatusNotFound || !strings.Contains(string(body), "web build") {
		t.Fatalf("got %d %q", rec.Code, body)
	}
}

func TestAngerCountsRecentBlocks(t *testing.T) {
	s, home, root := newTestServer(t, nil)
	dir := filepath.Join(home, ".angry-bear")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Format(time.RFC3339)
	line := at + " | " + filepath.Base(root) + " | claude | abcd | Edit | main.go | BLOCK | go-standards\n"
	if err := os.WriteFile(filepath.Join(dir, "events.log"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, "GET", "/api/anger", "", nil)
	if !strings.Contains(rec.Body.String(), `"score":1`) {
		t.Fatalf("anger = %s", rec.Body)
	}
	if strings.Contains(rec.Body.String(), "project_root") {
		t.Fatalf("anger still names a project: %s", rec.Body)
	}
}

func TestRejectsForeignHost(t *testing.T) {
	s, _, _ := newTestServer(t, fstest.MapFS{"index.html": {Data: []byte("x")}})
	for path, want := range map[string]int{"/api/events": 200, "/": 200} {
		for host, code := range map[string]int{"127.0.0.1:4321": want, "localhost:4321": want, "evil.example:4321": 403, "127.0.0.1:9999": 403} {
			req := httptest.NewRequest("GET", path, nil)
			req.Host = host
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, req)
			if rec.Code != code {
				t.Errorf("GET %s Host %s = %d, want %d", path, host, rec.Code, code)
			}
		}
	}
}

func TestRuleEditsNeedDestinationAndWriteIt(t *testing.T) {
	_, _, root := newTestServer(t, nil)
	repoFile := filepath.Join(root, ".angry-bear", "skill_enforcement.json")
	if err := os.MkdirAll(filepath.Dir(repoFile), 0o755); err != nil {
		t.Fatal(err)
	}
	repoRules := `{"version":1,"tools":[{"tool":"Edit","path":"**/*.go","skill":"go-standards","agent":"*"}]}`
	if err := os.WriteFile(repoFile, []byte(repoRules), 0o644); err != nil {
		t.Fatal(err)
	}
	s2, err := New(Options{Home: t.TempDir(), Root: root, Token: testToken, Origin: testOrigin,
		HookHealth: func() map[string]bool { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s2, "DELETE", "/api/rules/0", "", authed); rec.Code != http.StatusBadRequest {
		t.Fatalf("no body = %d, want 400", rec.Code)
	}
	if rec := do(t, s2, "DELETE", "/api/rules/0", `{"destination":"nowhere"}`, authed); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad destination = %d, want 400", rec.Code)
	}
	if rec := do(t, s2, "DELETE", "/api/rules/0", `{"destination":"repo"}`, authed); rec.Code != http.StatusOK {
		t.Fatalf("DELETE = %d: %s", rec.Code, rec.Body)
	}
	data, err := os.ReadFile(repoFile)
	if err != nil {
		t.Fatal(err)
	}
	var cfg engine.Config
	if err := json.Unmarshal(data, &cfg); err != nil || len(cfg.Tools) != 0 {
		t.Fatalf("repo file = %s (%v)", data, err)
	}
}

type projectsResponse struct {
	Data []struct {
		Key        string               `json:"key"`
		Name       string               `json:"name"`
		LastHookAt time.Time            `json:"last_hook_at"`
		Agents     map[string]time.Time `json:"agents"`
		SkillCount int                  `json:"skill_count"`
		Skipped    bool                 `json:"skipped"`
	} `json:"data"`
}

func recordProjects(t *testing.T, home string) (string, string) {
	t.Helper()
	a, b := t.TempDir(), t.TempDir()
	now := time.Now()
	if err := project.Record(home, a, "claude", now.Add(-5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := project.Record(home, b, "cursor", now.Add(-9*time.Hour)); err != nil {
		t.Fatal(err)
	}
	return project.KeyOf(a), project.KeyOf(b)
}

func TestGetProjectsListsDetected(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	if err := engine.SetSkipped(home, keyB, true); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, "GET", "/api/projects", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var got projectsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 2 {
		t.Fatalf("projects = %+v, want 2", got.Data)
	}
	skipped := map[string]bool{}
	for _, p := range got.Data {
		skipped[p.Key] = p.Skipped
		if p.Key == keyA && p.Agents["claude"].IsZero() {
			t.Errorf("project %s has no claude hook time: %+v", p.Key, p)
		}
	}
	if skipped[keyA] || !skipped[keyB] {
		t.Errorf("skipped = %v, want only %s skipped", skipped, keyB)
	}
}

func TestSkipRequiresTokenAndKnownKey(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, _ := recordProjects(t, home)
	body := `{"key":"` + keyA + `","skipped":true}`
	if rec := do(t, s, "PUT", "/api/projects/skip", body, map[string]string{"Origin": testOrigin}); rec.Code != http.StatusForbidden {
		t.Fatalf("no token = %d, want 403", rec.Code)
	}
	if rec := do(t, s, "PUT", "/api/projects/skip", `{"key":"nope","skipped":true}`, authed); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown key = %d, want 400", rec.Code)
	}
	rec := do(t, s, "PUT", "/api/projects/skip", body, authed)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid = %d: %s", rec.Code, rec.Body)
	}
	var got projectsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range got.Data {
		if p.Key == keyA {
			found = true
			if !p.Skipped {
				t.Errorf("project %s not skipped in response", keyA)
			}
		}
	}
	if !found {
		t.Fatalf("project %s missing from response: %s", keyA, rec.Body)
	}
	cfg, err := engine.LoadGlobalDefaults()
	if err != nil {
		t.Fatal(err)
	}
	if !engine.IsSkipped(cfg, keyA) {
		t.Errorf("config.json does not skip %s", keyA)
	}
}

func TestAgentsLiveAndIdle(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	recordProjects(t, home)
	rec := do(t, s, "GET", "/api/agents", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var got struct {
		Data []struct {
			Agent      string    `json:"agent"`
			Installed  bool      `json:"installed"`
			Live       bool      `json:"live"`
			LastHookAt time.Time `json:"last_hook_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 2 || got.Data[0].Agent != "claude" || got.Data[1].Agent != "cursor" {
		t.Fatalf("agents = %+v", got.Data)
	}
	claude, cursor := got.Data[0], got.Data[1]
	if !claude.Installed || !claude.Live || claude.LastHookAt.IsZero() {
		t.Errorf("claude = %+v, want installed and live", claude)
	}
	if cursor.Installed || cursor.Live || cursor.LastHookAt.IsZero() {
		t.Errorf("cursor = %+v, want not installed, not live, last hook set", cursor)
	}
}

func writeEventLog(t *testing.T, home string, lines ...string) {
	t.Helper()
	appendTo(t, events.LogPath(home), strings.Join(lines, "\n")+"\n")
}

func eventLine(at time.Time, project, agent string) string {
	return at.UTC().Format(time.RFC3339) + " | " + project + " | " + agent + " | abcd | Edit | main.go | BLOCK | go-standards"
}

type eventsResponse struct {
	Data []struct {
		Project string `json:"project"`
		Agent   string `json:"agent"`
		At      string `json:"at"`
	} `json:"data"`
}

func getEvents(t *testing.T, s *Server, query string) eventsResponse {
	t.Helper()
	rec := do(t, s, "GET", "/api/events"+query, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/events%s = %d: %s", query, rec.Code, rec.Body)
	}
	var got eventsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestEventsFilteredByProjectAgentRange(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	nameA, nameB := filepath.Base(keyA), filepath.Base(keyB)
	now := time.Now()
	writeEventLog(t, home,
		eventLine(now.Add(-3*24*time.Hour), nameA, "claude"),
		eventLine(now.Add(-3*time.Hour), nameA, "claude"),
		eventLine(now.Add(-2*time.Hour), keyB, "cursor"),
		eventLine(now.Add(-time.Hour), nameB, "claude"),
	)
	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"default range is 24h, newest first", "", []string{nameB, keyB, nameA}},
		{"7d range adds the old event", "?range=7d", []string{nameB, keyB, nameA, nameA}},
		{"project by key", "?project=" + url.QueryEscape(keyA), []string{nameA}},
		{"path-keyed project matches its folder name and its key", "?project=" + url.QueryEscape(keyB), []string{nameB, keyB}},
		{"agent", "?agent=cursor", []string{keyB}},
		{"project and agent", "?project=" + url.QueryEscape(keyB) + "&agent=claude", []string{nameB}},
		{"limit applies after filtering", "?project=" + url.QueryEscape(keyB) + "&limit=1", []string{nameB}},
	}
	for _, c := range cases {
		var got []string
		for _, e := range getEvents(t, s, c.query).Data {
			got = append(got, e.Project)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if rec := do(t, s, "GET", "/api/events?range=1y", "", nil); rec.Code != http.StatusBadRequest {
		t.Errorf("bad range = %d, want 400", rec.Code)
	}
}

func TestSkippedProjectEventsHidden(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	if err := engine.SetSkipped(home, keyB, true); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	writeEventLog(t, home, eventLine(now, filepath.Base(keyA), "claude"), eventLine(now, filepath.Base(keyB), "claude"))
	for _, query := range []string{"", "?project=" + url.QueryEscape(keyB)} {
		for _, e := range getEvents(t, s, query).Data {
			if e.Project == filepath.Base(keyB) {
				t.Errorf("query %q returned an event of the skipped project", query)
			}
		}
	}
}

func TestAngerFilteredByProjectAndAgent(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	now := time.Now()
	writeEventLog(t, home,
		eventLine(now, filepath.Base(keyA), "claude"),
		eventLine(now, filepath.Base(keyB), "cursor"),
		eventLine(now, filepath.Base(keyB), "claude"),
		eventLine(now.Add(-30*time.Hour), filepath.Base(keyA), "claude"),
	)
	cases := map[string]int{
		"":                                  3,
		"?project=" + url.QueryEscape(keyA): 1,
		"?project=" + url.QueryEscape(keyB): 2,
		"?agent=cursor":                     1,
		"?range=bogus":                      3,
	}
	for query, want := range cases {
		rec := do(t, s, "GET", "/api/anger"+query, "", nil)
		var got struct {
			Data struct {
				Score int `json:"score"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Data.Score != want {
			t.Errorf("anger%s: got %d, want %d", query, got.Data.Score, want)
		}
	}
}

func TestRunsFilteredByProject(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, keyB := recordProjects(t, home)
	writeRunOf(t, s, "run-a", keyA)
	writeRunOf(t, s, "run-b", keyB)
	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"run-a", "run-b"}},
		{"?project=" + url.QueryEscape(keyA), []string{"run-a"}},
		{"?project=" + url.QueryEscape(keyB), []string{"run-b"}},
	}
	for _, c := range cases {
		rec := do(t, s, "GET", "/api/judge/runs"+c.query, "", nil)
		var got struct {
			Data []struct {
				ID      string `json:"id"`
				Project string `json:"project"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, r := range got.Data {
			ids = append(ids, r.ID)
			if want := map[string]string{"run-a": keyA, "run-b": keyB}[r.ID]; r.Project != want {
				t.Errorf("run %s project = %q, want %q", r.ID, r.Project, want)
			}
		}
		slices.Sort(ids)
		if !slices.Equal(ids, c.want) {
			t.Errorf("runs%s: got %v, want %v", c.query, ids, c.want)
		}
	}
}

func TestRunsFilteredBySince(t *testing.T) {
	s, home, _ := newTestServer(t, nil)
	keyA, _ := recordProjects(t, home)
	dir := writeRunOf(t, s, "old", keyA)
	meta := `{"id":"old","top":` + jsonString(keyA) + `,"started":"` + time.Now().Add(-48*time.Hour).UTC().Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, "run.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, "GET", "/api/judge/runs", "", nil)
	if strings.TrimSpace(rec.Body.String()) != `{"data":[]}` {
		t.Fatalf("24h runs = %s, want none", rec.Body)
	}
	rec = do(t, s, "GET", "/api/judge/runs?range=7d", "", nil)
	if !strings.Contains(rec.Body.String(), `"id":"old"`) {
		t.Fatalf("7d runs = %s, want old", rec.Body)
	}
}
