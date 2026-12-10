package console

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
	"github.com/bluebear-io/angry-bear/internal/workspace"
)

const (
	testToken  = "tok"
	testOrigin = "http://127.0.0.1:4321"
)

func newTestServer(t *testing.T, dist fstest.MapFS) (*Server, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	s, err := New(Options{
		Home:       home,
		Token:      testToken,
		Origin:     testOrigin,
		Dist:       dist,
		Agents:     []string{"claude", "cursor", "gemini"},
		HookHealth: func() map[string]bool { return map[string]bool{"claude": true} },
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, home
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

func TestMutationNeedsToken(t *testing.T) {
	s, _ := newTestServer(t, nil)
	rec := do(t, s, "DELETE", "/api/events", "", map[string]string{"Origin": testOrigin})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestMutationRejectsForeignOrigin(t *testing.T) {
	s, _ := newTestServer(t, nil)
	rec := do(t, s, "DELETE", "/api/events", "",
		map[string]string{"X-Angry-Bear-Token": testToken, "Origin": "https://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestMutationAcceptsLocalhostOrigin(t *testing.T) {
	s, _ := newTestServer(t, nil)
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

// recordRepo records a hook run in a fresh directory without a remote and
// returns that root and its project key.
func recordRepo(t *testing.T, home string) (string, string) {
	t.Helper()
	root := t.TempDir()
	if err := project.Record(home, project.KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatal(err)
	}
	return root, project.KeyOf(root)
}

func TestProjectEditsNeedAKnownProject(t *testing.T) {
	s, home := newTestServer(t, nil)
	_, known := recordRepo(t, home)
	_, skipped := recordRepo(t, home)
	err := engine.SetSkipped(home, skipped, true)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		key  string
		want int
	}{
		{"unknown project", "acme/nope", http.StatusBadRequest},
		{"skipped project", skipped, http.StatusBadRequest},
		{"known project", known, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(t, s, "PUT", projectURL(c.key, "checks"), `{"skill":"go","pattern":"**","destination":"repo"}`, authed)
			if rec.Code != c.want {
				t.Errorf("got %d (%s), want %d", rec.Code, rec.Body, c.want)
			}
		})
	}
}

func TestRunsEmptyWhenJudgeNeverRan(t *testing.T) {
	s, _ := newTestServer(t, nil)
	rec := do(t, s, "GET", "/api/judge/runs", "", nil)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"data":[]}` {
		t.Fatalf("got %d %q", rec.Code, rec.Body)
	}
}

func TestRunRejectsPathTraversal(t *testing.T) {
	s, _ := newTestServer(t, nil)
	rec := do(t, s, "GET", "/api/judge/runs/..%2F..", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestEventsReadAndClear(t *testing.T) {
	s, home := newTestServer(t, nil)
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
	s, _ := newTestServer(t, dist)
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

func TestClientRouteWithDottedKeyServesIndex(t *testing.T) {
	dist := fstest.MapFS{
		"index.html":    {Data: []byte("<html>console</html>")},
		"assets/app.js": {Data: []byte("js")},
	}
	s, _ := newTestServer(t, dist)
	for _, target := range []string{
		"/projects/" + url.PathEscape("/Users/me/my.repo"),
		"/projects/" + url.PathEscape("github.com/acme/widgets.js"),
	} {
		rec := do(t, s, "GET", target, "", nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "console") {
			t.Fatalf("%s: got %d %q", target, rec.Code, rec.Body)
		}
	}
}

func TestMissingBuildIs404(t *testing.T) {
	s, _ := newTestServer(t, fstest.MapFS{".gitkeep": {}})
	rec := do(t, s, "GET", "/", "", nil)
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != http.StatusNotFound || !strings.Contains(string(body), "web build") {
		t.Fatalf("got %d %q", rec.Code, body)
	}
}

func TestAngerCountsRecentBlocks(t *testing.T) {
	s, home := newTestServer(t, nil)
	dir := filepath.Join(home, ".angry-bear")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Format(time.RFC3339)
	line := at + " | proj | claude | abcd | Edit | main.go | BLOCK | go-standards\n"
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
	s, _ := newTestServer(t, fstest.MapFS{"index.html": {Data: []byte("x")}})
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
	if err := project.Record(home, project.KeyOf(a), a, "claude", now.Add(-5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := project.Record(home, project.KeyOf(b), b, "cursor", now.Add(-9*time.Hour)); err != nil {
		t.Fatal(err)
	}
	return project.KeyOf(a), project.KeyOf(b)
}

func TestGetProjectsListsDetected(t *testing.T) {
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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
	if len(got.Data) != 3 || got.Data[0].Agent != "claude" || got.Data[1].Agent != "cursor" || got.Data[2].Agent != "gemini" {
		t.Fatalf("agents = %+v, want every registered agent: claude, cursor, gemini", got.Data)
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
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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
	s, home := newTestServer(t, nil)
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

func TestRunsOfDeletedCheckoutsKeepTheirProject(t *testing.T) {
	s, home := newTestServer(t, nil)
	gone := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	kept := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	key := project.KeyOf(kept)
	for _, root := range []string{gone, kept} {
		if err := project.Record(home, key, root, "claude", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	// A run recorded with its project, from a worktree removed since.
	dir := writeRunOf(t, s, "keyed", filepath.Join(t.TempDir(), "removed-worktree"))
	meta := `{"id":"keyed","top":"/nowhere/removed","project":` + jsonString(key) + `,"started":"` + time.Now().UTC().Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, "run.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	// A run recorded before runs named their project, from a root the registry still lists.
	writeRunOf(t, s, "legacy", gone)

	rec := do(t, s, "GET", "/api/judge/runs?project="+url.QueryEscape(key), "", nil)
	var got struct {
		Data []struct {
			ID      string `json:"id"`
			Project string `json:"project"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	var ids []string
	for _, r := range got.Data {
		ids = append(ids, r.ID)
		if r.Project != key {
			t.Errorf("run %s project = %q, want %q", r.ID, r.Project, key)
		}
	}
	slices.Sort(ids)
	if want := []string{"keyed", "legacy"}; !slices.Equal(ids, want) {
		t.Errorf("got runs %v, want %v", ids, want)
	}
}

func gitRepoWithRemote(t *testing.T, remote string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", remote}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return dir
}

func writeSkill(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, ".claude", "skills", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: d\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func markLoaded(t *testing.T, root, agent, skill string) {
	t.Helper()
	p, err := workspace.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.StateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"session_id":"s-` + agent + `","agent":"` + agent + `","invoked_skills":["` + skill + `"]}`
	if err := os.WriteFile(filepath.Join(p.StateDir, "s-"+agent+".json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

type skillsGroup struct {
	Project string     `json:"project"`
	Name    string     `json:"name"`
	Skills  []skillDTO `json:"skills"`
}

func TestSkillsGroupedByProject(t *testing.T) {
	s, home := newTestServer(t, nil)
	now := time.Now()
	gone := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	kept := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	for _, root := range []string{gone, kept} {
		if err := project.Record(home, project.KeyOf(root), root, "claude", now); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	writeSkill(t, kept, "widgets-style")
	markLoaded(t, kept, "claude", "widgets-style")

	plain, plainKey := recordRepo(t, home)
	writeSkill(t, plain, "plain-skill")

	deleted, _ := recordRepo(t, home)
	if err := os.RemoveAll(deleted); err != nil {
		t.Fatal(err)
	}
	_, skippedKey := recordRepo(t, home)
	if err := engine.SetSkipped(home, skippedKey, true); err != nil {
		t.Fatal(err)
	}

	type want struct {
		project  string
		skill    string
		loadedBy []string
	}
	cases := []struct {
		name  string
		query string
		want  []want
	}{
		{"all projects with a checkout, by name", "", []want{
			{plainKey, "plain-skill", []string{}},
			{"acme/widgets", "widgets-style", []string{"claude"}},
		}},
		{"one project", "?project=" + url.QueryEscape(plainKey), []want{{plainKey, "plain-skill", []string{}}}},
		{"agent narrows loaded_by", "?agent=cursor", []want{
			{plainKey, "plain-skill", []string{}},
			{"acme/widgets", "widgets-style", []string{}},
		}},
		{"skipped project hidden even when selected", "?project=" + url.QueryEscape(skippedKey), nil},
	}
	for _, c := range cases {
		rec := do(t, s, "GET", "/api/skills"+c.query, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", c.name, rec.Code, rec.Body)
		}
		var got struct {
			Data []skillsGroup `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		var flat []want
		for _, g := range got.Data {
			for _, sk := range g.Skills {
				flat = append(flat, want{g.Project, sk.Name, sk.LoadedBy})
			}
		}
		if len(flat) != len(c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, flat, c.want)
			continue
		}
		for i := range flat {
			if flat[i].project != c.want[i].project || flat[i].skill != c.want[i].skill || !slices.Equal(flat[i].loadedBy, c.want[i].loadedBy) {
				t.Errorf("%s: got %+v, want %+v", c.name, flat, c.want)
				break
			}
		}
	}
}

func TestSkillsFollowProjectSettings(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	if err := project.Record(home, project.KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatal(err)
	}
	writeSkill(t, root, "default-place")
	for _, name := range []string{"custom-a", "custom-b"} {
		dir := filepath.Join(root, "custom", "skills", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: d\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	q := "?project=acme%2Fwidgets"
	g := getSettings(t, s, q).Data.Settings
	g.SkillPaths = []string{"custom/skills"}
	if rec := putSettings(t, s, q, g); rec.Code != http.StatusOK {
		t.Fatalf("PUT settings = %d: %s", rec.Code, rec.Body)
	}

	rec := do(t, s, "GET", "/api/skills"+q, "", nil)
	var skills struct {
		Data []skillsGroup `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &skills); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	var names []string
	for _, grp := range skills.Data {
		for _, sk := range grp.Skills {
			names = append(names, sk.Name)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"custom-a", "custom-b"}) {
		t.Errorf("got skills %v, want [custom-a custom-b]", names)
	}

	rec = do(t, s, "GET", "/api/projects", "", nil)
	var projects struct {
		Data []struct {
			Key        string `json:"key"`
			SkillCount int    `json:"skill_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &projects); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	if len(projects.Data) != 1 || projects.Data[0].SkillCount != 2 {
		t.Errorf("got projects %+v, want acme/widgets with 2 skills", projects.Data)
	}
}

type settingsResponse struct {
	Data struct {
		Settings      engine.GlobalConfig `json:"settings"`
		EditableLevel string              `json:"editable_level"`
		JudgeModels   []engine.JudgeModel `json:"judge_models"`
		JudgeEfforts  []string            `json:"judge_efforts"`
		JudgeDefaults judgeDefaults       `json:"judge_defaults"`
	} `json:"data"`
}

func getSettings(t *testing.T, s *Server, query string) settingsResponse {
	t.Helper()
	rec := do(t, s, "GET", "/api/settings"+query, "", nil)
	var got settingsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("GET settings%s: decoding %s: %v", query, rec.Body, err)
	}
	return got
}

func putSettings(t *testing.T, s *Server, query string, g engine.GlobalConfig) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return do(t, s, "PUT", "/api/settings"+query, string(body), authed)
}

// recordSlugRepo records a checkout of acme/widgets and returns the repo
// config dir the hooks read its settings from.
func recordSlugRepo(t *testing.T, home string) string {
	t.Helper()
	root := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	if err := project.Record(home, project.KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatal(err)
	}
	return engine.RepoConfigDir(home, engine.ResolveRepoIdentity(root))
}

func TestSettingsLevels(t *testing.T) {
	s, home := newTestServer(t, nil)
	repoDir := recordSlugRepo(t, home)
	_, pathKey := recordRepo(t, home)
	_, skippedKey := recordRepo(t, home)
	if err := engine.SetSkipped(home, skippedKey, true); err != nil {
		t.Fatal(err)
	}
	appendTo(t, filepath.Join(repoDir, "config.json"), `{"default_agent":"cursor"}`)
	qSlug := "?project=acme%2Fwidgets"

	cases := []struct {
		name        string
		query       string
		wantLevel   string
		wantAgent   string
		wantPutCode int
		putAgent    string
		writtenAt   string
	}{
		{"no project edits the machine defaults", "", "global", "*", http.StatusOK, "claude",
			filepath.Join(home, ".angry-bear", "config.json")},
		{"a project with a remote edits its repo config dir", qSlug, "project", "cursor", http.StatusOK, "codex",
			filepath.Join(repoDir, "config.json")},
		{"a project without a remote is read-only", "?project=" + url.QueryEscape(pathKey), "none", "claude", http.StatusBadRequest, "x", ""},
		{"several projects are read-only", qSlug + "&project=" + url.QueryEscape(pathKey), "none", "claude", http.StatusBadRequest, "x", ""},
	}
	for _, c := range cases {
		got := getSettings(t, s, c.query)
		if got.Data.EditableLevel != c.wantLevel || got.Data.Settings.DefaultAgent != c.wantAgent {
			t.Errorf("%s: GET got level %q agent %q, want %q %q", c.name, got.Data.EditableLevel, got.Data.Settings.DefaultAgent, c.wantLevel, c.wantAgent)
		}
		edited := got.Data.Settings
		edited.DefaultAgent = c.putAgent
		edited.SkippedProjects = nil
		rec := putSettings(t, s, c.query, edited)
		if rec.Code != c.wantPutCode {
			t.Fatalf("%s: PUT got %d (%s), want %d", c.name, rec.Code, rec.Body, c.wantPutCode)
		}
		if c.writtenAt == "" {
			continue
		}
		data, err := os.ReadFile(c.writtenAt)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var onDisk engine.GlobalConfig
		if err := json.Unmarshal(data, &onDisk); err != nil {
			t.Fatal(err)
		}
		if onDisk.DefaultAgent != c.putAgent {
			t.Errorf("%s: %s default_agent got %q, want %q", c.name, c.writtenAt, onDisk.DefaultAgent, c.putAgent)
		}
	}
	machine, err := engine.LoadGlobalDefaultsFrom(home)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(machine.SkippedProjects, skippedKey) {
		t.Errorf("machine skipped_projects got %v, want it to keep %s", machine.SkippedProjects, skippedKey)
	}
	hook, err := engine.LoadGlobalConfigFromDir(repoDir)
	if err != nil {
		t.Fatal(err)
	}
	if hook.DefaultAgent != "codex" {
		t.Errorf("hook's view of the project default_agent got %q, want codex", hook.DefaultAgent)
	}
	if rec := do(t, s, "GET", "/api/settings?project=acme%2Fnope", "", nil); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown project: got %d, want 400", rec.Code)
	}
}

func TestSettingsSaveKeepsKeysItDoesNotKnow(t *testing.T) {
	s, home := newTestServer(t, nil)
	repoDir := recordSlugRepo(t, home)
	machinePath := engine.GlobalConfigPath(home)
	repoPath := filepath.Join(repoDir, "config.json")
	appendTo(t, machinePath, `{"future_key":"kept","default_agent":"*"}`)
	appendTo(t, repoPath, `{"future_key":"kept too"}`)

	for _, q := range []string{"", "?project=acme%2Fwidgets"} {
		edited := getSettings(t, s, q).Data.Settings
		edited.DefaultAgent = "codex"
		edited.SkippedProjects = nil
		if rec := putSettings(t, s, q, edited); rec.Code != http.StatusOK {
			t.Fatalf("PUT settings%s = %d: %s", q, rec.Code, rec.Body)
		}
	}
	for path, want := range map[string]string{machinePath: "kept", repoPath: "kept too"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var onDisk map[string]any
		if err := json.Unmarshal(data, &onDisk); err != nil {
			t.Fatal(err)
		}
		if onDisk["future_key"] != want {
			t.Errorf("%s got %s, want future_key %q kept", path, data, want)
		}
	}
}

func TestProjectSettingsFollowMachineDefaults(t *testing.T) {
	s, home := newTestServer(t, nil)
	repoDir := recordSlugRepo(t, home)
	setJudge := func(enabled bool) {
		t.Helper()
		err := engine.UpdateGlobalFile(home, func(cfg map[string]any) {
			cfg["skill_ttl_minutes"] = 30
			cfg["judge"] = map[string]any{"enabled": enabled, "checker_model": "claude-sonnet-5-5"}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	setJudge(false)
	q := "?project=acme%2Fwidgets"

	edited := getSettings(t, s, q).Data.Settings
	edited.SkillTTLMinutes = 45
	if rec := putSettings(t, s, q, edited); rec.Code != http.StatusOK {
		t.Fatalf("PUT got %d (%s), want 200", rec.Code, rec.Body)
	}
	data, err := os.ReadFile(filepath.Join(repoDir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var onDisk map[string]any
	if err := json.Unmarshal(data, &onDisk); err != nil {
		t.Fatal(err)
	}
	if len(onDisk) != 1 || onDisk["skill_ttl_minutes"] != float64(45) {
		t.Errorf("project file got %s, want only skill_ttl_minutes 45", data)
	}

	setJudge(true)
	hook, err := engine.LoadGlobalConfigFromDir(repoDir)
	if err != nil {
		t.Fatal(err)
	}
	if hook.Judge == nil || hook.Judge.Enabled == nil || !*hook.Judge.Enabled || hook.SkillTTLMinutes != 45 {
		t.Errorf("effective project settings got judge %+v ttl %d, want judge enabled by the machine and ttl 45", hook.Judge, hook.SkillTTLMinutes)
	}

	cleared := getSettings(t, s, q).Data.Settings
	cleared.SkillTTLMinutes = 0
	if rec := putSettings(t, s, q, cleared); rec.Code != http.StatusBadRequest {
		t.Errorf("clearing a machine value: got %d (%s), want 400", rec.Code, rec.Body)
	}
}

func TestProjectSettingsSaveTheJudgesModelAndEffort(t *testing.T) {
	s, home := newTestServer(t, nil)
	repoDir := recordSlugRepo(t, home)
	err := engine.UpdateGlobalFile(home, func(cfg map[string]any) {
		cfg["judge"] = map[string]any{"enabled": true, "checker_model": "claude-sonnet-5-5"}
	})
	if err != nil {
		t.Fatal(err)
	}
	q := "?project=acme%2Fwidgets"

	edited := getSettings(t, s, q).Data.Settings
	edited.Judge.CheckerEffort = "high"
	edited.Judge.ParentModel = "claude-haiku-5-5"
	if rec := putSettings(t, s, q, edited); rec.Code != http.StatusOK {
		t.Fatalf("PUT got %d (%s), want 200", rec.Code, rec.Body)
	}
	data, err := os.ReadFile(filepath.Join(repoDir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var onDisk map[string]any
	if err := json.Unmarshal(data, &onDisk); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"judge": map[string]any{"checker_effort": "high", "parent_model": "claude-haiku-5-5"}}
	if !reflect.DeepEqual(onDisk, want) {
		t.Errorf("project file got %s, want only the changed judge keys", data)
	}
	got := getSettings(t, s, q).Data.Settings.Judge
	if got.CheckerModel != "claude-sonnet-5-5" || got.CheckerEffort != "high" || got.ParentModel != "claude-haiku-5-5" {
		t.Errorf("reloaded judge settings got %+v, want claude-sonnet-5-5 high and parent claude-haiku-5-5", got)
	}

	alias := getSettings(t, s, q).Data.Settings
	alias.Judge.CheckerModel = "sonnet"
	rec := putSettings(t, s, q, alias)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "checker_model") {
		t.Errorf("a model outside the list: got %d (%s), want 400 naming checker_model", rec.Code, rec.Body)
	}

	edited.Judge.ParentEffort = "extreme"
	rec = putSettings(t, s, q, edited)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "parent_effort") {
		t.Errorf("an unknown effort: got %d (%s), want 400 naming parent_effort", rec.Code, rec.Body)
	}
}

func TestSettingsOfferTheJudgesModelsAndEfforts(t *testing.T) {
	s, _ := newTestServer(t, nil)
	got := getSettings(t, s, "").Data
	if !reflect.DeepEqual(got.JudgeModels, engine.JudgeModels) || !reflect.DeepEqual(got.JudgeEfforts, engine.JudgeEfforts) {
		t.Errorf("got models %+v and efforts %v, want engine's lists", got.JudgeModels, got.JudgeEfforts)
	}
	want := judgeDefaults{CheckerModel: judge.DefaultCheckerModel, ParentModel: judge.DefaultParentModel, Effort: judge.DefaultEffort}
	if got.JudgeDefaults != want {
		t.Errorf("got defaults %+v, want the judge's %+v", got.JudgeDefaults, want)
	}
}

func TestRunsReadUnderAnInvalidJudgeConfig(t *testing.T) {
	s, home := newTestServer(t, nil)
	err := engine.UpdateGlobalFile(home, func(cfg map[string]any) {
		cfg["judge"] = map[string]any{"checker_model": "sonnet", "parent_effort": "extreme"}
	})
	if err != nil {
		t.Fatal(err)
	}
	writeRunOf(t, s, "old", t.TempDir())

	if rec := do(t, s, "GET", "/api/judge/runs", "", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"old"`) {
		t.Errorf("run list got %d (%s), want 200 listing the run", rec.Code, rec.Body)
	}
	if rec := do(t, s, "GET", "/api/judge/runs/old", "", nil); rec.Code != http.StatusOK {
		t.Errorf("run detail got %d (%s), want 200", rec.Code, rec.Body)
	}
}

func TestMachineConfigReadFromConsoleHome(t *testing.T) {
	s, home := newTestServer(t, nil)
	_, key := recordRepo(t, home)
	if err := engine.SetSkipped(home, key, true); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	var got projectsResponse
	if err := json.Unmarshal(do(t, s, "GET", "/api/projects", "", nil).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 1 || !got.Data[0].Skipped {
		t.Errorf("projects got %+v, want %s skipped by the console home's config", got.Data, key)
	}
}

func TestCheckerReview(t *testing.T) {
	s, _ := newTestServer(t, nil)
	runDir := filepath.Join(mustRunsDir(t, s), "rev")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	patch := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,1 +1,2 @@\n" +
		"     1 |  package a\n     2 | +var _ = f()\n"
	if err := os.WriteFile(filepath.Join(runDir, "checker-0.patch"), []byte(patch), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, _ := json.Marshal(judge.RunMeta{ID: "rev", Top: testTop, Started: summaryStart, Checkers: []judge.Checker{
		{Skill: "errors", Aspect: judge.Aspect{Name: "errors", Text: "Never drop an error."}, Files: []judge.File{{Path: "a.go"}}, Patch: "checker-0.patch"},
	}})
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), meta, 0o644); err != nil {
		t.Fatal(err)
	}
	idx := 0
	ev, _ := json.Marshal(judge.RunEvent{Type: judge.EventFinding, CheckerIndex: &idx, File: "a.go", Line: 2, Severity: "block", Summary: "error dropped"})
	if err := os.WriteFile(filepath.Join(runDir, "events.jsonl"), append(ev, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	rec := do(t, s, "GET", "/api/judge/runs/rev/checkers/0", "", nil)
	var got struct {
		Data judge.CheckerReview `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	r := got.Data
	if rec.Code != http.StatusOK || !r.DiffKept || r.Rule != "Never drop an error." || len(r.Files) != 1 {
		t.Fatalf("review = %d %+v", rec.Code, r)
	}
	if line := r.Files[0].Hunks[0].Lines[1]; len(line.Comments) != 1 || line.Comments[0].Rule != "error dropped" {
		t.Errorf("the finding sits under line 2: %+v", line)
	}
	for path, want := range map[string]int{
		"/api/judge/runs/rev/checkers/1":     http.StatusNotFound,
		"/api/judge/runs/rev/checkers/x":     http.StatusBadRequest,
		"/api/judge/runs/nope/checkers/0":    http.StatusNotFound,
		"/api/judge/runs/..%2F../checkers/0": http.StatusBadRequest,
	} {
		if rec := do(t, s, "GET", path, "", nil); rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
	}
}

const demoKey = "acme/widgets"

// demoRepo is a git checkout of demoKey recorded as a project.
func demoRepo(t *testing.T, home string) string {
	t.Helper()
	root := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	err := project.Record(home, demoKey, root, "claude", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func projectURL(key, suffix string) string {
	return "/api/projects/" + url.PathEscape(key) + "/" + suffix
}

func writeRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	err := os.MkdirAll(filepath.Dir(p), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(p, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func TestProjectTreeListsOneLevel(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeRepoFile(t, root, "README.md", "x")
	writeRepoFile(t, root, "docs/a.md", "x")
	writeRepoFile(t, root, "docs/deep/b.md", "x")
	writeRepoFile(t, root, "docs/deep/c.md", "x")

	type tree struct {
		Dir     string `json:"dir"`
		Entries []struct {
			Name string `json:"name"`
			Path string `json:"path"`
			Dir  bool   `json:"dir"`
		} `json:"entries"`
	}
	get := func(query string) tree {
		t.Helper()
		rec := do(t, s, "GET", projectURL(demoKey, "tree")+query, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET tree%s = %d: %s", query, rec.Code, rec.Body)
		}
		var got tree
		err := json.Unmarshal(rec.Body.Bytes(), &got)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	describe := func(tr tree) []string {
		var out []string
		for _, e := range tr.Entries {
			out = append(out, e.Path+"|"+strconv.FormatBool(e.Dir))
		}
		return out
	}
	got, want := describe(get("")), []string{"docs|true", "README.md|false"}
	if !slices.Equal(got, want) {
		t.Fatalf("root = %v, want %v", got, want)
	}
	docs := get("?dir=docs")
	got, want = describe(docs), []string{"docs/deep|true", "docs/a.md|false"}
	if !slices.Equal(got, want) || docs.Dir != "docs" {
		t.Fatalf("docs = %v (dir %q), want %v", got, docs.Dir, want)
	}
	rec := do(t, s, "GET", projectURL(demoKey, "tree")+"?dir=../", "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("dir=../ = %d, want 400", rec.Code)
	}
}

type contextBody struct {
	Always []struct {
		Path    string `json:"path"`
		Present bool   `json:"present"`
	} `json:"always"`
	Picked []struct {
		Path    string `json:"path"`
		Present bool   `json:"present"`
	} `json:"picked"`
}

func decodeContext(t *testing.T, rec *httptest.ResponseRecorder) contextBody {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("context = %d: %s", rec.Code, rec.Body)
	}
	var got contextBody
	err := json.Unmarshal(rec.Body.Bytes(), &got)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestProjectContextRoundTrip(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeRepoFile(t, root, "AGENTS.md", "rules")
	writeRepoFile(t, root, "docs/style.md", "style")
	u := projectURL(demoKey, "context")

	got := decodeContext(t, do(t, s, "GET", u, "", nil))
	if len(got.Always) != 2 || got.Always[0].Path != "AGENTS.md" || !got.Always[0].Present ||
		got.Always[1].Path != "CLAUDE.md" || got.Always[1].Present || len(got.Picked) != 0 {
		t.Fatalf("empty context = %+v", got)
	}

	got = decodeContext(t, do(t, s, "PUT", u, `{"picked":["docs/style.md"]}`, authed))
	if len(got.Picked) != 1 || got.Picked[0].Path != "docs/style.md" || !got.Picked[0].Present {
		t.Fatalf("after PUT = %+v", got)
	}
	g, err := engine.LoadGlobalDefaultsFrom(home)
	if err != nil {
		t.Fatal(err)
	}
	picks := engine.ContextPicks(g, demoKey)
	if !slices.Equal(picks, []string{"docs/style.md"}) {
		t.Fatalf("stored picks = %v", picks)
	}
	err = os.Remove(filepath.Join(root, "docs", "style.md"))
	if err != nil {
		t.Fatal(err)
	}
	got = decodeContext(t, do(t, s, "GET", u, "", nil))
	if got.Picked[0].Present {
		t.Fatalf("removed file still present: %+v", got)
	}
}

func TestProjectContextRejectsBadPicks(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeRepoFile(t, root, "docs/ok.md", "x")
	outside := filepath.Join(t.TempDir(), "secret")
	err := os.WriteFile(outside, []byte("x"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	err = os.Symlink(outside, filepath.Join(root, "link.md"))
	if err != nil {
		t.Fatal(err)
	}
	u := projectURL(demoKey, "context")
	for _, pick := range []string{"../x", outside, "docs", "missing.md", "link.md"} {
		rec := do(t, s, "PUT", u, `{"picked":[`+jsonString(pick)+`]}`, authed)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("pick %q = %d, want 400: %s", pick, rec.Code, rec.Body)
		}
	}
	got := decodeContext(t, do(t, s, "GET", u, "", nil))
	if len(got.Picked) != 0 {
		t.Fatalf("a rejected pick was stored: %+v", got)
	}
}

func TestProjectContextKeepsSavedPicksThatAreGone(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeRepoFile(t, root, "gone.md", "x")
	writeRepoFile(t, root, "ok.md", "x")
	u := projectURL(demoKey, "context")
	decodeContext(t, do(t, s, "PUT", u, `{"picked":["gone.md","ok.md"]}`, authed))
	err := os.Remove(filepath.Join(root, "gone.md"))
	if err != nil {
		t.Fatal(err)
	}

	got := decodeContext(t, do(t, s, "PUT", u, `{"picked":["gone.md"]}`, authed))
	if len(got.Picked) != 1 || got.Picked[0].Path != "gone.md" || got.Picked[0].Present {
		t.Fatalf("got %+v, want gone.md kept and shown missing", got)
	}
	for _, picks := range []string{`["gone.md","../x"]`, `["gone.md","new.md"]`} {
		rec := do(t, s, "PUT", u, `{"picked":`+picks+`}`, authed)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("got %d for picks %s, want 400", rec.Code, picks)
		}
	}
}

func TestProjectContextSymlinkOutsideIsNotPresent(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	outside := filepath.Join(t.TempDir(), "secret.md")
	err := os.WriteFile(outside, []byte("x"), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CLAUDE.md", "link.md"} {
		err = os.Symlink(outside, filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
	}
	err = engine.SetContextPicks(home, demoKey, []string{"link.md"})
	if err != nil {
		t.Fatal(err)
	}
	got := decodeContext(t, do(t, s, "GET", projectURL(demoKey, "context"), "", nil))
	if got.Always[1].Path != "CLAUDE.md" || got.Always[1].Present || got.Picked[0].Present {
		t.Fatalf("got %+v, want links that leave the repository not present", got)
	}
}

type checksBody struct {
	MachineAvailable bool   `json:"machine_available"`
	MachineReason    string `json:"machine_reason"`
	Skills           []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Global      bool   `json:"global"`
		Checks      []struct {
			Pattern     string `json:"pattern"`
			Destination string `json:"destination"`
		} `json:"checks"`
	} `json:"skills"`
}

func decodeChecks(t *testing.T, rec *httptest.ResponseRecorder) checksBody {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("checks = %d: %s", rec.Code, rec.Body)
	}
	var got checksBody
	err := json.Unmarshal(rec.Body.Bytes(), &got)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func readRulesFile(t *testing.T, path string) []engine.Rule {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var cfg engine.Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Tools
}

func TestProjectChecksAddEditDelete(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeSkill(t, root, "go-standards")
	writeSkill(t, root, "docs-style")
	repoFile := filepath.Join(root, ".angry-bear", "skill_enforcement.json")
	machineFile := filepath.Join(engine.RepoConfigDir(home, engine.ResolveRepoIdentity(root)), "skill_enforcement.json")
	u := projectURL(demoKey, "checks")
	other := engine.Rule{Tool: "Edit", Path: "docs/**", Skill: "docs-style", Agent: "*"}

	rec := do(t, s, "PUT", u, `{"skill":"docs-style","pattern":"docs/**","destination":"repo"}`, authed)
	decodeChecks(t, rec)
	rec = do(t, s, "PUT", u, `{"skill":"go-standards","pattern":"**/*.go","destination":"repo"}`, authed)
	got := decodeChecks(t, rec)
	var goChecks int
	for _, sk := range got.Skills {
		if sk.Name == "go-standards" {
			goChecks = len(sk.Checks)
			if goChecks != 1 || sk.Checks[0].Pattern != "**/*.go" || sk.Checks[0].Destination != "repo" {
				t.Fatalf("go-standards checks = %+v", sk.Checks)
			}
		}
	}
	if goChecks != 1 {
		t.Fatalf("go-standards missing from %+v", got)
	}
	wantGo := []engine.Rule{
		{Tool: "Edit", Path: "**/*.go", Skill: "go-standards", Agent: "*"},
		{Tool: "Write", Path: "**/*.go", Skill: "go-standards", Agent: "*"},
	}
	for _, w := range wantGo {
		if !slices.Contains(readRulesFile(t, repoFile), w) {
			t.Fatalf("repo file lacks %+v: %+v", w, readRulesFile(t, repoFile))
		}
	}

	// Edit: repo -> machine moves the check and keeps the repo's other rules.
	rec = do(t, s, "PUT", u, `{"skill":"go-standards","pattern":"**/*.go","destination":"machine","replace":{"pattern":"**/*.go","destination":"repo"}}`, authed)
	got = decodeChecks(t, rec)
	for _, sk := range got.Skills {
		if sk.Name == "go-standards" && (len(sk.Checks) != 1 || sk.Checks[0].Destination != "machine") {
			t.Fatalf("after edit go-standards = %+v", sk.Checks)
		}
	}
	for _, r := range readRulesFile(t, repoFile) {
		if r.Skill == "go-standards" {
			t.Fatalf("old rule left in repo file: %+v", r)
		}
	}
	if !slices.Contains(readRulesFile(t, repoFile), other) {
		t.Fatalf("other rule lost from repo file: %+v", readRulesFile(t, repoFile))
	}
	for _, w := range wantGo {
		if !slices.Contains(readRulesFile(t, machineFile), w) {
			t.Fatalf("machine file lacks %+v: %+v", w, readRulesFile(t, machineFile))
		}
	}

	// Delete removes only that check.
	rec = do(t, s, "DELETE", u, `{"skill":"go-standards","pattern":"**/*.go","destination":"machine"}`, authed)
	got = decodeChecks(t, rec)
	n := len(readRulesFile(t, machineFile))
	if n != 0 {
		t.Fatalf("machine file still has %d rules", n)
	}
	if !slices.Contains(readRulesFile(t, repoFile), other) {
		t.Fatalf("delete touched the repo file: %+v", readRulesFile(t, repoFile))
	}
	rec = do(t, s, "DELETE", u, `{"skill":"go-standards","pattern":"**/*.go","destination":"machine"}`, authed)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleting a missing check = %d, want 404", rec.Code)
	}
	rec = do(t, s, "PUT", u, `{"skill":"x","pattern":"","destination":"repo"}`, authed)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty pattern = %d, want 400", rec.Code)
	}
}

func writeRulesFile(t *testing.T, path string, rules []engine.Rule) {
	t.Helper()
	data, err := json.Marshal(engine.Config{Version: 1, Tools: rules})
	if err != nil {
		t.Fatal(err)
	}
	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, data, 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func checkPatterns(got checksBody, skill string) []string {
	var out []string
	for _, sk := range got.Skills {
		if sk.Name != skill {
			continue
		}
		for _, c := range sk.Checks {
			out = append(out, c.Pattern+"|"+c.Destination)
		}
	}
	slices.Sort(out)
	return out
}

func TestProjectChecksAreTheRulesTheJudgeMaps(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeSkill(t, root, "go-standards")
	repoFile := filepath.Join(root, ".angry-bear", "skill_enforcement.json")
	bash := engine.Rule{Tool: "Bash", Path: "scripts/**", Skill: "go-standards", Agent: "*"}
	command := engine.Rule{Tool: "*", Path: "cmd/**", Command: "git", Skill: "go-standards", Agent: "*"}
	writeRulesFile(t, repoFile, []engine.Rule{
		{Tool: "*", Path: "src/**", Skill: "go-standards", Agent: "*"},
		{Tool: "Edit", Path: "src/**", Skill: "go-standards", Agent: "*"},
		{Tool: "", Path: "lib/**", Skill: "go-standards", Agent: "*"},
		{Tool: "MultiEdit", Path: "multi/**", Skill: "go-standards", Agent: "*"},
		bash,
		command,
	})
	u := projectURL(demoKey, "checks")

	got := checkPatterns(decodeChecks(t, do(t, s, "GET", u, "", nil)), "go-standards")
	want := []string{"lib/**|repo", "multi/**|repo", "src/**|repo"}
	if !slices.Equal(got, want) {
		t.Fatalf("got checks %v, want %v", got, want)
	}
	var skills struct {
		Data []skillsGroup `json:"data"`
	}
	err := json.Unmarshal(do(t, s, "GET", "/api/skills", "", nil).Body.Bytes(), &skills)
	if err != nil {
		t.Fatal(err)
	}
	if len(skills.Data) != 1 || len(skills.Data[0].Skills) != 1 || len(skills.Data[0].Skills[0].Checks) != 3 {
		t.Fatalf("got skills %+v, want go-standards with 3 checks", skills.Data)
	}

	rec := do(t, s, "DELETE", u, `{"skill":"go-standards","pattern":"src/**","destination":"repo"}`, authed)
	got = checkPatterns(decodeChecks(t, rec), "go-standards")
	if !slices.Equal(got, []string{"lib/**|repo", "multi/**|repo"}) {
		t.Fatalf("got checks after delete %v, want src/** gone", got)
	}
	for _, r := range readRulesFile(t, repoFile) {
		if r.Path == "src/**" {
			t.Fatalf("got rule %+v left after delete, want every src/** rule gone", r)
		}
	}
	rules := readRulesFile(t, repoFile)
	if !slices.Contains(rules, bash) || !slices.Contains(rules, command) {
		t.Fatalf("got rules %+v, want the Bash and command rules kept", rules)
	}
}

func TestProjectCheckReplaceKeepsEachRulesAgentAndTool(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeSkill(t, root, "go-standards")
	repoFile := filepath.Join(root, ".angry-bear", "skill_enforcement.json")
	machineFile := filepath.Join(engine.RepoConfigDir(home, engine.ResolveRepoIdentity(root)), "skill_enforcement.json")
	writeRulesFile(t, repoFile, []engine.Rule{
		{Tool: "*", Path: "a/**", Skill: "go-standards", Agent: "claude"},
		{Tool: "Edit", Path: "a/**", Skill: "go-standards", Agent: "cursor"},
	})
	u := projectURL(demoKey, "checks")

	rec := do(t, s, "PUT", u, `{"skill":"go-standards","pattern":"b/**","destination":"repo","replace":{"pattern":"a/**","destination":"repo"}}`, authed)
	decodeChecks(t, rec)
	want := []engine.Rule{
		{Tool: "*", Path: "b/**", Skill: "go-standards", Agent: "claude"},
		{Tool: "Edit", Path: "b/**", Skill: "go-standards", Agent: "cursor"},
	}
	got := readRulesFile(t, repoFile)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got repo rules %+v, want %+v", got, want)
	}

	rec = do(t, s, "PUT", u, `{"skill":"go-standards","pattern":"c/**","destination":"machine","replace":{"pattern":"b/**","destination":"repo"}}`, authed)
	decodeChecks(t, rec)
	want = []engine.Rule{
		{Tool: "*", Path: "c/**", Skill: "go-standards", Agent: "claude"},
		{Tool: "Edit", Path: "c/**", Skill: "go-standards", Agent: "cursor"},
	}
	got = readRulesFile(t, machineFile)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got machine rules %+v, want %+v", got, want)
	}
	n := len(readRulesFile(t, repoFile))
	if n != 0 {
		t.Fatalf("got %d repo rules after the move, want 0", n)
	}
}

func TestProjectChecksSayWhetherThisMachineCanHoldThem(t *testing.T) {
	s, home := newTestServer(t, nil)
	demoRepo(t, home)
	got := decodeChecks(t, do(t, s, "GET", projectURL(demoKey, "checks"), "", nil))
	if !got.MachineAvailable || got.MachineReason != "" {
		t.Fatalf("a project with a remote: available=%v reason=%q", got.MachineAvailable, got.MachineReason)
	}

	root := t.TempDir()
	out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput()
	if err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	key := project.KeyOf(root)
	err = project.Record(home, key, root, "claude", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	u := projectURL(key, "checks")
	got = decodeChecks(t, do(t, s, "GET", u, "", nil))
	refused := do(t, s, "PUT", u, `{"skill":"x","pattern":"**","destination":"machine"}`, authed)
	if refused.Code != http.StatusBadRequest {
		t.Fatalf("machine check without a remote = %d, want 400", refused.Code)
	}
	if got.MachineAvailable || got.MachineReason == "" || !strings.Contains(refused.Body.String(), got.MachineReason) {
		t.Fatalf("no remote: available=%v reason=%q, refusal %s", got.MachineAvailable, got.MachineReason, refused.Body)
	}
}

func TestProjectChecksMarkGlobalSkills(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeSkill(t, root, "local-skill")
	writeSkill(t, home, "user-skill")
	g := getSettings(t, s, "?project=acme%2Fwidgets").Data.Settings
	g.SkillPaths = append(g.SkillPaths, filepath.Join(home, ".claude", "skills"))
	rec := putSettings(t, s, "?project=acme%2Fwidgets", g)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT settings = %d: %s", rec.Code, rec.Body)
	}
	got := decodeChecks(t, do(t, s, "GET", projectURL(demoKey, "checks"), "", nil))
	global := map[string]bool{}
	for _, sk := range got.Skills {
		global[sk.Name] = sk.Global
	}
	if global["local-skill"] || !global["user-skill"] {
		t.Fatalf("global flags = %v", global)
	}
}

func writeSkillFile(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name, "SKILL.md")
	err := os.MkdirAll(filepath.Dir(p), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(p, []byte("---\nname: "+name+"\ndescription: "+name+" rules\n---\n"+body), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// skillsWithGlobal is demoRepo with one skill in the repo and one at user
// level, which the project's settings list.
func skillsWithGlobal(t *testing.T) *Server {
	t.Helper()
	s, home := newTestServer(t, nil)
	root := demoRepo(t, home)
	writeSkillFile(t, filepath.Join(root, ".claude", "skills"), "local-skill", "# Local\n\n```go\nfmt.Println()\n```\n")
	userSkills := filepath.Join(home, ".claude", "skills")
	writeSkillFile(t, userSkills, "user-skill", "# User level\n")
	g := getSettings(t, s, "?project=acme%2Fwidgets").Data.Settings
	g.SkillPaths = append(g.SkillPaths, userSkills)
	rec := putSettings(t, s, "?project=acme%2Fwidgets", g)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT settings = %d: %s", rec.Code, rec.Body)
	}
	return s
}

func TestSkillsNameTheirProjectAndChecks(t *testing.T) {
	s := skillsWithGlobal(t)
	rec := do(t, s, "PUT", projectURL(demoKey, "checks"), `{"skill":"local-skill","pattern":"**/*.go","destination":"repo"}`, authed)
	decodeChecks(t, rec)

	rec = do(t, s, "GET", "/api/skills", "", nil)
	var got struct {
		Data []skillsGroup `json:"data"`
	}
	err := json.Unmarshal(rec.Body.Bytes(), &got)
	if err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	if len(got.Data) != 1 {
		t.Fatalf("groups = %+v", got.Data)
	}
	byName := map[string]skillDTO{}
	for _, sk := range got.Data[0].Skills {
		byName[sk.Name] = sk
	}
	local, user := byName["local-skill"], byName["user-skill"]
	if local.Project != demoKey || !slices.Equal(local.Checks, []string{"**/*.go"}) {
		t.Errorf("local-skill = %+v", local)
	}
	if user.Project != "global" || len(user.Checks) != 0 || user.Checks == nil {
		t.Errorf("user-skill = %+v", user)
	}
}

type skillContentBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Project     string `json:"project"`
	Markdown    string `json:"markdown"`
}

func TestSkillContentServesTheResolvedSkillFile(t *testing.T) {
	s := skillsWithGlobal(t)
	cases := []struct {
		skill, project, markdown string
	}{
		{"local-skill", demoKey, "# Local\n\n```go\nfmt.Println()\n```\n"},
		{"user-skill", "global", "# User level\n"},
	}
	for _, c := range cases {
		rec := do(t, s, "GET", "/api/skills/"+c.skill+"/content?project=acme%2Fwidgets", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d: %s", c.skill, rec.Code, rec.Body)
		}
		var got skillContentBody
		err := json.Unmarshal(rec.Body.Bytes(), &got)
		if err != nil {
			t.Fatal(err)
		}
		want := skillContentBody{Name: c.skill, Description: c.skill + " rules", Project: c.project, Markdown: c.markdown}
		if got != want {
			t.Errorf("%s = %+v, want %+v", c.skill, got, want)
		}
	}
}

func TestSkillContentNeverReadsAPath(t *testing.T) {
	s := skillsWithGlobal(t)
	for _, path := range []string{
		"/api/skills/no-such-skill/content?project=acme%2Fwidgets",
		"/api/skills/local-skill/content?project=acme%2Fnope",
		"/api/skills/local-skill/content?project=..%2F..",
		"/api/skills/local-skill/content",
		"/api/skills/..%2F..%2F..%2Fetc%2Fpasswd/content?project=acme%2Fwidgets",
		"/api/skills/local-skill%2FSKILL.md/content?project=acme%2Fwidgets",
		"/api/skills/..%2Fuser-skill/content?project=acme%2Fwidgets",
	} {
		rec := do(t, s, "GET", path, "", nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404: %s", path, rec.Code, rec.Body)
		}
	}
}
