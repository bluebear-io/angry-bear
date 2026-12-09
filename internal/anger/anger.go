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

// RunVerdict is a judge verdict; Project is the project key of the run's repository.
type RunVerdict struct {
	Project string
	At      time.Time
	Verdict *judge.Verdict
}

// Match selects what counts toward the score; an empty set means all.
type Match struct {
	Projects map[string]bool
	Agents   map[string]bool
}

func (m Match) project(key string) bool { return len(m.Projects) == 0 || m.Projects[key] }
func (m Match) agent(name string) bool  { return len(m.Agents) == 0 || m.Agents[name] }

// Compute scores the hook BLOCKs and run verdicts that match and fall in the
// last 24 hours. Each BLOCK and each refusing violation counts 1; warnings
// and passes count 0. Events match by their Project, which callers set to the
// project key. Runs carry no agent and count whenever their project matches.
func Compute(evs []events.Event, runs []RunVerdict, match Match, now time.Time) Anger {
	since := now.Add(-window)
	var a Anger
	for _, e := range evs {
		if !e.IsBlock || !match.project(e.Project) || !match.agent(e.Agent) || !e.At.After(since) {
			continue
		}
		a.Score++
		a.LastViolationAt = later(a.LastViolationAt, e.At)
	}
	for _, r := range runs {
		if !match.project(r.Project) || r.Verdict == nil || r.Verdict.Verdict == "error" || !r.At.After(since) {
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

// ForRun scores one judge run on its own: each refusing violation of its
// verdict counts 1. A run without a verdict yet, or with an error verdict,
// scores 0.
func ForRun(v *judge.Verdict, at time.Time) Anger {
	var a Anger
	if v != nil && v.Verdict != "error" {
		blocks, _ := judge.Decide(v)
		a.Score = len(blocks)
		if a.Score > 0 {
			a.LastViolationAt = at
		} else {
			a.LastPassAt = at
		}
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
