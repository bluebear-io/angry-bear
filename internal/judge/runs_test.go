package judge

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRunJobRecordsFlow(t *testing.T) {
	j, st := newJob(t, 2)
	j.Branch = "feat/x"
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}
	RunJob(context.Background(), j, r, st)
	runs, err := ListRuns(filepath.Join(st.Dir, "runs"))
	if err != nil || len(runs) != 1 {
		t.Fatalf("one run is recorded: %v %v", runs, err)
	}
	if runs[0].Branch != "feat/x" || runs[0].Session != "s" || len(runs[0].Checkers) != 2 {
		t.Errorf("run meta: %+v", runs[0])
	}
	_, evs, err := ReadRun(filepath.Join(st.Dir, "runs"), runs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, e := range evs {
		types = append(types, e.Type)
	}
	if len(types) != 6 || types[5] != EventVerdict || types[4] != EventParentStarted {
		t.Fatalf("events: %v", types)
	}
	counts := map[string]int{}
	for _, ty := range types[:4] {
		counts[ty]++
	}
	if counts[EventCheckerStarted] != 2 || counts[EventCheckerDone] != 2 {
		t.Errorf("checker events: %v", types)
	}
	if v := evs[5].Verdict; v == nil || v.Verdict != "pass" {
		t.Errorf("the verdict event carries the verdict: %+v", evs[5])
	}
}

func TestRecorderFailureKeepsVerdict(t *testing.T) {
	answer := func(SessionRequest) SessionResult { return SessionResult{Text: passJSON, CostUSD: cost(0.1)} }
	plain, pst := newJob(t, 1)
	RunJob(context.Background(), plain, &fakeRunner{answer: answer}, pst)
	want := readVerdict(t, plain.VerdictFile)

	j, st := newJob(t, 1)
	if err := os.WriteFile(filepath.Join(st.Dir, "runs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	RunJob(context.Background(), j, &fakeRunner{answer: answer}, st)
	if got := readVerdict(t, j.VerdictFile); !reflect.DeepEqual(got, want) {
		t.Errorf("the verdict is unchanged by a failing recorder: %+v vs %+v", got, want)
	}
}

func TestReadRunSkipsPartialLine(t *testing.T) {
	dir := t.TempDir()
	rec := NewRecorder(dir, RunMeta{ID: "a", Started: time.Now()}, NewStore(t.TempDir()))
	rec.Emit(RunEvent{Type: EventParentStarted})
	f, err := os.OpenFile(filepath.Join(dir, "a", "events.jsonl"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"type":"te`)
	f.Close()
	_, evs, err := ReadRun(dir, "a")
	if err != nil || len(evs) != 1 || evs[0].Type != EventParentStarted {
		t.Errorf("the complete events are returned: %v %v", evs, err)
	}
}

func TestPruneRunsKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(t.TempDir())
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 52; i++ {
		at := base.Add(time.Duration(i) * time.Minute)
		id, err := NewRunID(at)
		if err != nil {
			t.Fatal(err)
		}
		NewRecorder(dir, RunMeta{ID: id, Started: at}, st)
	}
	if err := os.MkdirAll(filepath.Join(dir, "0-stray"), 0o755); err != nil {
		t.Fatal(err)
	}
	runs, err := ListRuns(dir)
	if err != nil || len(runs) != KeepRuns {
		t.Fatalf("%d runs remain: %v", len(runs), err)
	}
	if want := base.Add(51 * time.Minute); !runs[0].Started.Equal(want) {
		t.Errorf("newest first: %v", runs[0].Started)
	}
	if want := base.Add(2 * time.Minute); !runs[len(runs)-1].Started.Equal(want) {
		t.Errorf("the two oldest are gone: %v", runs[len(runs)-1].Started)
	}
	if _, err := os.Stat(filepath.Join(dir, "0-stray")); err != nil {
		t.Errorf("a directory that is not a run is left alone: %v", err)
	}
}

func TestRunJobRecordsSessionEvents(t *testing.T) {
	j, st := newJob(t, 1)
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		req.OnEvent(SessionEvent{Kind: EventToolUse, Tool: "Read", Path: "a.go"})
		req.OnEvent(SessionEvent{Kind: EventText, Text: "looks fine"})
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}
	RunJob(context.Background(), j, r, st)
	dir := filepath.Join(st.Dir, "runs")
	runs, err := ListRuns(dir)
	if err != nil || len(runs) != 1 {
		t.Fatalf("one run is recorded: %v %v", runs, err)
	}
	_, evs, err := ReadRun(dir, runs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var tool *RunEvent
	for i, e := range evs {
		if e.Type == EventToolUse && e.Checker == "parent" {
			tool = &evs[i]
		}
	}
	if tool == nil || tool.Tool != "Read" || tool.Path != "a.go" {
		t.Errorf("the parent's tool use is recorded under its label: %+v", evs)
	}
}

func TestRunJobSplitsFindingLinesFromText(t *testing.T) {
	j, st := newJob(t, 1)
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		req.OnEvent(SessionEvent{Kind: EventText, Text: "checking\nFINDING: a.go:7 high bad thing\n\nmore"})
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}
	RunJob(context.Background(), j, r, st)
	dir := filepath.Join(st.Dir, "runs")
	runs, err := ListRuns(dir)
	if err != nil || len(runs) != 1 {
		t.Fatalf("one run is recorded: %v %v", runs, err)
	}
	_, evs, err := ReadRun(dir, runs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var findings, texts []RunEvent
	for _, e := range evs {
		switch e.Type {
		case EventFinding:
			findings = append(findings, e)
		case EventText:
			texts = append(texts, e)
		}
	}
	if len(findings) == 0 || findings[0].File != "a.go" || findings[0].Line != 7 || findings[0].Severity != "high" || findings[0].Summary != "bad thing" {
		t.Errorf("finding event: %+v", findings)
	}
	if len(texts) == 0 || texts[0].Text != "checking\nmore" {
		t.Errorf("remaining lines are one text event: %+v", texts)
	}
}

func TestRunJobMarksUnreadableCheckerFailed(t *testing.T) {
	cases := []struct {
		name       string
		text       string
		wantFailed bool
	}{
		{"readable", passJSON, false},
		{"unreadable", "I could not finish.", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j, st := newJob(t, 1)
			r := &fakeRunner{answer: func(SessionRequest) SessionResult {
				return SessionResult{Text: tc.text, CostUSD: cost(0.1)}
			}}
			RunJob(context.Background(), j, r, st)
			dir := filepath.Join(st.Dir, "runs")
			runs, err := ListRuns(dir)
			if err != nil || len(runs) != 1 {
				t.Fatalf("one run is recorded: %v %v", runs, err)
			}
			_, evs, err := ReadRun(dir, runs[0].ID)
			if err != nil {
				t.Fatal(err)
			}
			var done *RunEvent
			for i, e := range evs {
				if e.Type == EventCheckerDone {
					done = &evs[i]
				}
			}
			if done == nil {
				t.Fatalf("no checker_done: %+v", evs)
			}
			if done.Failed != tc.wantFailed || (tc.wantFailed && done.Reason == "") {
				t.Errorf("checker_done failed=%v reason=%q, want failed=%v with a reason", done.Failed, done.Reason, tc.wantFailed)
			}
		})
	}
}

func recordedEvents(t *testing.T, st *Store) []RunEvent {
	t.Helper()
	dir := filepath.Join(st.Dir, "runs")
	runs, err := ListRuns(dir)
	if err != nil || len(runs) != 1 {
		t.Fatalf("one run is recorded: %v %v", runs, err)
	}
	_, evs, err := ReadRun(dir, runs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func TestRunJobTellsApartCheckersSharingAnAspectName(t *testing.T) {
	j, st := newJob(t, 2)
	j.Checkers[0].Aspect.Name = "go: errors"
	j.Checkers[1].Aspect.Name = "go: errors"
	j.Checkers[1].Files = []File{{Path: "b.go"}}
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		if strings.Contains(req.Prompt, "b.go") && req.Model == "claude-sonnet-5-5" {
			req.OnEvent(SessionEvent{Kind: EventToolUse, Tool: "Read", Path: "b.go"})
		}
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}
	RunJob(context.Background(), j, r, st)
	reads := map[int]string{}
	started := map[int]bool{}
	for _, e := range recordedEvents(t, st) {
		switch e.Type {
		case EventCheckerStarted:
			if e.CheckerIndex == nil {
				t.Fatalf("checker_started without an index: %+v", e)
			}
			started[*e.CheckerIndex] = true
		case EventToolUse:
			if e.CheckerIndex == nil {
				t.Fatalf("tool_use without an index: %+v", e)
			}
			reads[*e.CheckerIndex] = e.Path
		case EventParentStarted, EventVerdict:
			if e.CheckerIndex != nil {
				t.Errorf("%s carries a checker index: %+v", e.Type, e)
			}
		}
	}
	if !started[0] || !started[1] {
		t.Errorf("each checker starts under its own index: %v", started)
	}
	if len(reads) != 1 || reads[1] != "b.go" {
		t.Errorf("the tool use belongs to the checker of b.go only: %v", reads)
	}
}

func TestRunJobDoesNotRecordTheJSONReportAsText(t *testing.T) {
	j, st := newJob(t, 1)
	r := &fakeRunner{answer: func(req SessionRequest) SessionResult {
		req.OnEvent(SessionEvent{Kind: EventText, Text: "FINDING: a.go:3 high bare error\n\n" + passJSON})
		req.OnEvent(SessionEvent{Kind: EventText, Text: "  " + passJSON + "\n"})
		req.OnEvent(SessionEvent{Kind: EventText, Text: "{not a report}"})
		return SessionResult{Text: passJSON, CostUSD: cost(0.1)}
	}}
	RunJob(context.Background(), j, r, st)
	var texts []string
	findings := 0
	for _, e := range recordedEvents(t, st) {
		switch e.Type {
		case EventText:
			texts = append(texts, e.Text)
		case EventFinding:
			findings++
		}
	}
	if findings != 2 {
		t.Errorf("findings = %d, want one per session", findings)
	}
	want := []string{"{not a report}", "{not a report}"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("texts = %q, want only the text that is not a verdict: %q", texts, want)
	}
}

func TestRunJobVerdictCarriesTheTotalCost(t *testing.T) {
	cases := []struct {
		name   string
		answer func(req SessionRequest) SessionResult
		want   float64
	}{
		{"checkers and parent", func(req SessionRequest) SessionResult {
			if req.Model == "claude-opus-5-5" {
				return SessionResult{Text: passJSON, CostUSD: cost(0.5)}
			}
			return SessionResult{Text: passJSON, CostUSD: cost(0.25)}
		}, 1.0},
		{"parent unreadable", func(req SessionRequest) SessionResult {
			if req.Model == "claude-opus-5-5" {
				return SessionResult{Text: "no", CostUSD: cost(0.5)}
			}
			return SessionResult{Text: passJSON, CostUSD: cost(0.25)}
		}, 1.0},
		{"checker unreadable, parent never runs", func(req SessionRequest) SessionResult {
			return SessionResult{Text: "no", CostUSD: cost(0.25)}
		}, 0.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j, st := newJob(t, 2)
			RunJob(context.Background(), j, &fakeRunner{answer: tc.answer}, st)
			var verdict *RunEvent
			evs := recordedEvents(t, st)
			for i, e := range evs {
				if e.Type == EventVerdict {
					verdict = &evs[i]
				}
			}
			if verdict == nil || verdict.Cost != tc.want {
				t.Errorf("verdict event = %+v, want cost %v", verdict, tc.want)
			}
		})
	}
}
