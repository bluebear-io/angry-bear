// Package anger scores how angry the bear is from recent violations.
package anger

import (
	"time"

	"github.com/bluebear-io/angry-bear/internal/events"
	"github.com/bluebear-io/angry-bear/internal/judge"
)

type Level string

const (
	Calm    Level = "calm"
	Grumpy  Level = "grumpy"
	Angry   Level = "angry"
	Furious Level = "furious"
)

const window = 24 * time.Hour

type Anger struct {
	Score           int
	Level           Level
	Next            int // score where the next level starts; 0 at furious
	LastViolationAt time.Time
	LastPassAt      time.Time
}

type RunVerdict struct {
	Top     string
	At      time.Time
	Verdict *judge.Verdict
}

// Compute scores the hook BLOCKs of project and the run verdicts of top
// that fall in the last 24 hours. Each BLOCK and each refusing violation
// counts 1; warnings and passes count 0.
func Compute(evs []events.Event, runs []RunVerdict, project, top string, now time.Time) Anger {
	since := now.Add(-window)
	var a Anger
	for _, e := range evs {
		if !e.IsBlock || e.Project != project || !e.At.After(since) {
			continue
		}
		a.Score++
		a.LastViolationAt = later(a.LastViolationAt, e.At)
	}
	for _, r := range runs {
		if r.Top != top || r.Verdict == nil || r.Verdict.Verdict == "error" || !r.At.After(since) {
			continue
		}
		blocks, _ := judge.Decide(r.Verdict)
		if len(blocks) == 0 {
			a.LastPassAt = later(a.LastPassAt, r.At)
			continue
		}
		a.Score += len(blocks)
		a.LastViolationAt = later(a.LastViolationAt, r.At)
	}
	a.Level, a.Next = levelOf(a.Score)
	return a
}

func levelOf(score int) (Level, int) {
	switch {
	case score >= 10:
		return Furious, 0
	case score >= 5:
		return Angry, 10
	case score >= 1:
		return Grumpy, 5
	default:
		return Calm, 1
	}
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
