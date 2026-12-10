package console

import (
	"fmt"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

// runSummary is a run's outcome as the judge decides it: Refused comes from
// judge.Decide, so the console never re-implements what refuses a push.
type runSummary struct {
	// Status is "running" until the verdict event, then the verdict;
	// "overridden" for a push let through with the override option.
	Status   string `json:"status"`
	Refused  bool   `json:"refused"`
	Blocking int    `json:"blocking"`
	Warnings int    `json:"warnings"`
	// Refusing are the indexes of the verdict's violations that refuse the push.
	Refusing []int `json:"refusing,omitempty"`
	// TotalCost is what the checkers have spent while the run is going, then
	// the verdict's total, which includes the parent judge.
	TotalCost       float64 `json:"total_cost"`
	DurationSeconds *int    `json:"duration_seconds,omitempty"`
	Message         string  `json:"message,omitempty"`
	// Overridden is how many violations of an open refusal an overridden
	// push let through.
	Overridden int `json:"overridden,omitempty"`
}

// runDTO is a run's metadata with its summary, as the runs list and the
// stream's run message carry it.
type runDTO struct {
	judge.RunMeta
	// Project is the key of the project the run's top belongs to.
	Project string     `json:"project"`
	Summary runSummary `json:"summary"`
}

func summarizeRun(meta judge.RunMeta, evs []judge.RunEvent) runSummary {
	if meta.Override != nil {
		return runSummary{Status: "overridden", Overridden: meta.Override.Violations}
	}
	sum := runSummary{Status: "running"}
	for _, e := range evs {
		switch {
		case e.Type == judge.EventCheckerDone:
			sum.TotalCost += e.Cost
		case e.Type == judge.EventVerdict && e.Verdict != nil:
			sum.TotalCost = e.Cost
			sum.Status = e.Verdict.Verdict
			sum.Message = e.Verdict.Message
			blocks, warns := judge.Decide(e.Verdict)
			sum.Blocking, sum.Warnings, sum.Refused = len(blocks), len(warns), len(blocks) > 0
			for i, v := range e.Verdict.Violations {
				if judge.Refuses(v) {
					sum.Refusing = append(sum.Refusing, i)
				}
			}
			seconds := int(e.At.Sub(meta.Started).Seconds())
			sum.DurationSeconds = &seconds
		}
	}
	return sum
}

// readRunDTO reads run id from the runs dir, keyed by the project of its top.
func readRunDTO(dir, id string, sc *scope) (runDTO, error) {
	meta, evs, err := judge.ReadRun(dir, id)
	if err != nil {
		return runDTO{}, fmt.Errorf("reading run %s: %w", id, err)
	}
	return runDTO{RunMeta: meta, Project: sc.runKey(meta), Summary: summarizeRun(meta, evs)}, nil
}
