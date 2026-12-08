package anger

import (
	"testing"
	"time"

	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
)

var now = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

func block(project string, ago time.Duration) events.Event {
	return events.Event{At: now.Add(-ago), Action: "BLOCK", Project: project, IsBlock: true}
}

func blocks(n int) []events.Event {
	evs := make([]events.Event, n)
	for i := range evs {
		evs[i] = block("p", time.Minute)
	}
	return evs
}

func TestLevels(t *testing.T) {
	cases := []struct {
		score int
		level Level
		next  int
	}{
		{0, Calm, 1},
		{1, Grumpy, 5},
		{4, Grumpy, 5},
		{5, Angry, 10},
		{9, Angry, 10},
		{10, Furious, 0},
		{15, Furious, 0},
	}
	for _, c := range cases {
		got := Compute(blocks(c.score), nil, "p", "/top", now)
		if got.Score != c.score || got.Level != c.level || got.Next != c.next {
			t.Errorf("score %d: got %+v, want level %s next %d", c.score, got, c.level, c.next)
		}
	}
}

func TestComputeCounting(t *testing.T) {
	refusing := &judge.Verdict{Verdict: "fail", Violations: []judge.Violation{
		{Severity: judge.SeverityAsk},
		{Evidence: "x"},
		{Severity: judge.SeverityWarn, Evidence: "x"},
		{},
	}}
	pass := &judge.Verdict{Verdict: "pass"}
	cases := []struct {
		name string
		evs  []events.Event
		runs []RunVerdict
		want int
	}{
		{"old block", []events.Event{block("p", 25*time.Hour)}, nil, 0},
		{"exactly 24h", []events.Event{block("p", 24*time.Hour)}, nil, 0},
		{"other project", []events.Event{block("q", time.Minute)}, nil, 0},
		{"no project", []events.Event{block("", time.Minute)}, nil, 0},
		{"allow", []events.Event{{At: now, Action: "ALLOW", Project: "p"}}, nil, 0},
		{"refusing verdict adds blocks only", nil, []RunVerdict{{Top: "/top", At: now, Verdict: refusing}}, 2},
		{"other top", nil, []RunVerdict{{Top: "/other", At: now, Verdict: refusing}}, 0},
		{"old verdict", nil, []RunVerdict{{Top: "/top", At: now.Add(-25 * time.Hour), Verdict: refusing}}, 0},
		{"pass adds nothing", nil, []RunVerdict{{Top: "/top", At: now, Verdict: pass}}, 0},
		{"event plus verdict", []events.Event{block("p", time.Minute)}, []RunVerdict{{Top: "/top", At: now, Verdict: refusing}}, 3},
	}
	for _, c := range cases {
		if got := Compute(c.evs, c.runs, "p", "/top", now).Score; got != c.want {
			t.Errorf("%s: score %d, want %d", c.name, got, c.want)
		}
	}
}

func TestComputeTimestamps(t *testing.T) {
	refusing := &judge.Verdict{Verdict: "fail", Violations: []judge.Violation{{Severity: judge.SeverityAsk}}}
	runs := []RunVerdict{
		{Top: "/top", At: now.Add(-3 * time.Hour), Verdict: &judge.Verdict{Verdict: "pass"}},
		{Top: "/top", At: now.Add(-2 * time.Hour), Verdict: &judge.Verdict{Verdict: "pass"}},
		{Top: "/top", At: now.Add(-time.Hour), Verdict: refusing},
		{Top: "/top", At: now.Add(-time.Minute), Verdict: &judge.Verdict{Verdict: "error"}},
		{Top: "/top", At: now.Add(-30 * time.Hour), Verdict: &judge.Verdict{Verdict: "pass"}},
		{Top: "/top", At: now, Verdict: nil},
	}
	got := Compute([]events.Event{block("p", 10*time.Minute)}, runs, "p", "/top", now)
	if want := now.Add(-10 * time.Minute); !got.LastViolationAt.Equal(want) {
		t.Errorf("LastViolationAt %v, want %v", got.LastViolationAt, want)
	}
	if want := now.Add(-2 * time.Hour); !got.LastPassAt.Equal(want) {
		t.Errorf("LastPassAt %v, want %v", got.LastPassAt, want)
	}
	if got.Score != 2 {
		t.Errorf("score %d, want 2", got.Score)
	}
}

func TestErrorVerdictIsNeitherViolationNorPass(t *testing.T) {
	runs := []RunVerdict{{Top: "/top", At: now, Verdict: &judge.Verdict{Verdict: "error"}}}
	got := Compute(nil, runs, "p", "/top", now)
	if got.Score != 0 || !got.LastPassAt.IsZero() || !got.LastViolationAt.IsZero() {
		t.Errorf("got %+v", got)
	}
}
