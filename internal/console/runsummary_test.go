package console

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
)

// Within the runs list's default 24 hours.
var summaryStart = time.Now().UTC().Add(-time.Hour).Truncate(time.Second)

func verdictEvent(v judge.Verdict, after time.Duration) judge.RunEvent {
	return judge.RunEvent{Type: judge.EventVerdict, At: summaryStart.Add(after), Verdict: &v}
}

func checkerDone(cost float64) judge.RunEvent {
	return judge.RunEvent{Type: judge.EventCheckerDone, At: summaryStart.Add(time.Minute), Checker: "c", Cost: cost}
}

func TestSummarizeRun(t *testing.T) {
	block := judge.Violation{File: "a.go", Skill: "go", Rule: "r", Why: "w", Evidence: "x := 1", Severity: judge.SeverityBlock}
	warn := judge.Violation{File: "b.go", Skill: "go", Rule: "r", Why: "w", Severity: judge.SeverityWarn}
	two := 2 * time.Minute
	cases := []struct {
		name   string
		events []judge.RunEvent
		want   runSummary
	}{
		{
			name:   "running run has no verdict",
			events: []judge.RunEvent{checkerDone(0.1)},
			want:   runSummary{Status: "running", TotalCost: 0.1},
		},
		{
			name:   "a fail with warnings only does not refuse",
			events: []judge.RunEvent{checkerDone(0.25), checkerDone(0.5), verdictEvent(judge.Verdict{Verdict: "fail", Violations: []judge.Violation{warn}}, two)},
			want:   runSummary{Status: "fail", Warnings: 1, DurationSeconds: ptr(120)},
		},
		{
			name:   "a finished run costs the verdict's total, parent judge included",
			events: []judge.RunEvent{checkerDone(0.25), checkerDone(0.5), withCost(verdictEvent(judge.Verdict{Verdict: "pass", Violations: []judge.Violation{}}, two), 1.25)},
			want:   runSummary{Status: "pass", TotalCost: 1.25, DurationSeconds: ptr(120)},
		},
		{
			name:   "a blocking violation refuses",
			events: []judge.RunEvent{verdictEvent(judge.Verdict{Verdict: "fail", Violations: []judge.Violation{block, warn}}, two)},
			want:   runSummary{Status: "fail", Refused: true, Blocking: 1, Warnings: 1, Refusing: []int{0}, DurationSeconds: ptr(120)},
		},
		{
			name:   "a block without evidence only warns, an ask refuses",
			events: []judge.RunEvent{verdictEvent(judge.Verdict{Verdict: "fail", Violations: []judge.Violation{{File: "a.go", Severity: judge.SeverityBlock}, {File: "b.go", Severity: judge.SeverityAsk}}}, two)},
			want:   runSummary{Status: "fail", Refused: true, Blocking: 1, Warnings: 1, Refusing: []int{1}, DurationSeconds: ptr(120)},
		},
		{
			name:   "an error verdict carries its reason",
			events: []judge.RunEvent{verdictEvent(judge.Verdict{Verdict: "error", Message: "no readable verdict"}, two)},
			want:   runSummary{Status: "error", Message: "no readable verdict", DurationSeconds: ptr(120)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := summarizeRun(judge.RunMeta{Started: summaryStart}, tc.events)
			gj, _ := json.Marshal(got)
			wj, _ := json.Marshal(tc.want)
			if string(gj) != string(wj) {
				t.Errorf("summary = %s, want %s", gj, wj)
			}
		})
	}
}

func TestSummarizeOverride(t *testing.T) {
	meta := judge.RunMeta{Started: summaryStart, Override: &judge.Override{Command: "git push -o angry-bear-override", Violations: 2}}
	got := summarizeRun(meta, nil)
	if got.Status != "overridden" || got.Overridden != 2 || got.Refused || got.Blocking != 0 {
		t.Errorf("summary = %+v, want overridden with 2 violations let through", got)
	}
}

func ptr(n int) *int { return &n }

func withCost(e judge.RunEvent, cost float64) judge.RunEvent {
	e.Cost = cost
	return e
}

func writeRun(t *testing.T, s *Server, id string, events ...judge.RunEvent) {
	t.Helper()
	dir := filepath.Join(mustRunsDir(t, s), id)
	meta, _ := json.Marshal(judge.RunMeta{ID: id, Top: testTop, Started: summaryStart})
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.json"), meta, 0o644); err != nil {
		t.Fatal(err)
	}
	var lines []byte
	for _, e := range events {
		b, _ := json.Marshal(e)
		lines = append(append(lines, b...), '\n')
	}
	if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), lines, 0o644); err != nil {
		t.Fatal(err)
	}
}

type summaryBody struct {
	ID      string `json:"id"`
	Summary struct {
		Status  string `json:"status"`
		Refused bool   `json:"refused"`
	} `json:"summary"`
}

func TestRunsCarryTheirSummary(t *testing.T) {
	s, _ := newTestServer(t, nil)
	refusing := judge.Violation{File: "a.go", Skill: "go", Rule: "r", Why: "w", Severity: judge.SeverityAsk}
	writeRun(t, s, "r1", verdictEvent(judge.Verdict{Verdict: "fail", Violations: []judge.Violation{refusing}}, time.Minute))

	var list struct{ Data []summaryBody }
	if err := json.Unmarshal(do(t, s, "GET", "/api/judge/runs", "", nil).Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != "r1" || !list.Data[0].Summary.Refused || list.Data[0].Summary.Status != "fail" {
		t.Errorf("list = %+v", list.Data)
	}

	var detail struct{ Data summaryBody }
	if err := json.Unmarshal(do(t, s, "GET", "/api/judge/runs/r1", "", nil).Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if !detail.Data.Summary.Refused {
		t.Errorf("detail summary = %+v", detail.Data.Summary)
	}
}

func TestStreamResendsRunWhenItsVerdictArrives(t *testing.T) {
	s, _ := newTestServer(t, nil)
	writeRun(t, s, "r1")
	c := connectStream(t, s)
	c.expect(t, "snapshot")
	b, _ := json.Marshal(verdictEvent(judge.Verdict{Verdict: "pass", Violations: []judge.Violation{}}, time.Minute))
	appendTo(t, filepath.Join(mustRunsDir(t, s), "r1", "events.jsonl"), string(b)+"\n")
	c.expect(t, "run_event")
	c.expect(t, "anger")
	var run summaryBody
	if err := json.Unmarshal(c.expect(t, "run"), &run); err != nil {
		t.Fatal(err)
	}
	if run.ID != "r1" || run.Summary.Status != "pass" || run.Summary.Refused {
		t.Errorf("run = %+v", run)
	}
}

func TestRunDetailNamesItsProject(t *testing.T) {
	s, home := newTestServer(t, nil)
	root := filepath.Join(t.TempDir(), "widgets")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := project.Record(home, project.KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatal(err)
	}
	writeRunOf(t, s, "r1", root)

	var detail struct {
		Data struct {
			Project     string              `json:"project"`
			ProjectName string              `json:"project_name"`
			JudgeModels []engine.JudgeModel `json:"judge_models"`
		}
	}
	if err := json.Unmarshal(do(t, s, "GET", "/api/judge/runs/r1", "", nil).Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Data.Project != project.KeyOf(root) || detail.Data.ProjectName != "widgets" {
		t.Errorf("got project %q named %q, want %q named widgets", detail.Data.Project, detail.Data.ProjectName, project.KeyOf(root))
	}
	if !reflect.DeepEqual(detail.Data.JudgeModels, engine.JudgeModels) {
		t.Errorf("got judge models %+v, want engine's list to name the run's models", detail.Data.JudgeModels)
	}
}

func TestRunDetailCarriesThatRunsAnger(t *testing.T) {
	s, home := newTestServer(t, nil)
	refusing := judge.Violation{File: "a.go", Skill: "go", Rule: "r", Why: "w", Severity: judge.SeverityAsk}
	warning := judge.Violation{File: "b.go", Skill: "go", Rule: "r", Why: "w", Severity: judge.SeverityWarn}
	writeRun(t, s, "refused", verdictEvent(judge.Verdict{Verdict: "fail", Violations: []judge.Violation{refusing, refusing, warning}}, time.Minute))
	writeRun(t, s, "passed", verdictEvent(judge.Verdict{Verdict: "pass", Violations: []judge.Violation{}}, time.Minute))
	writeRun(t, s, "judging")
	// Other violations in the last 24 hours must not reach a run's own bear.
	writeEventLog(t, home, eventLine(time.Now().Add(-time.Hour), "p", "claude"), eventLine(time.Now().Add(-time.Hour), "p", "claude"))

	cases := []struct {
		run   string
		score int
		level string
	}{
		{"refused", 2, "grumpy"},
		{"passed", 0, "calm"},
		{"judging", 0, "calm"},
	}
	for _, c := range cases {
		t.Run(c.run, func(t *testing.T) {
			var detail struct {
				Data struct {
					Anger angerDTO `json:"anger"`
				}
			}
			if err := json.Unmarshal(do(t, s, "GET", "/api/judge/runs/"+c.run, "", nil).Body.Bytes(), &detail); err != nil {
				t.Fatal(err)
			}
			got := detail.Data.Anger
			if got.Score != c.score || got.Level != c.level {
				t.Errorf("got score %d level %q, want %d %q", got.Score, got.Level, c.score, c.level)
			}
		})
	}
}
