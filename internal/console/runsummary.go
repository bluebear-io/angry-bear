package console

import (
	"github.com/bluebear-io/angry-bear/internal/judge"
	"github.com/bluebear-io/angry-bear/internal/project"
)

// runSummary is a run's outcome as the judge decides it: Refused comes from
// judge.Decide, so the console never re-implements what refuses a push.
type runSummary struct {
	// Status is "running" until the verdict event, then the verdict.
	Status   string `json:"status"`
	Refused  bool   `json:"refused"`
	Blocking int    `json:"blocking"`
	Warnings int    `json:"warnings"`
	// TotalCost is what the checkers have spent while the run is going, then
	// the verdict's total, which includes the parent judge.
	TotalCost       float64 `json:"total_cost"`
	DurationSeconds *int    `json:"duration_seconds,omitempty"`
	Message         string  `json:"message,omitempty"`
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
			seconds := int(e.At.Sub(meta.Started).Seconds())
			sum.DurationSeconds = &seconds
		}
	}
	return sum
}

func (s *Server) readRunDTO(id string) (runDTO, error) {
	return s.readRunDTOOf(id, "")
}

// readRunDTOOf reads run id; key is its project key, resolved from the run's
// top when empty.
func (s *Server) readRunDTOOf(id, key string) (runDTO, error) {
	dir, err := s.runsDir()
	if err != nil {
		return runDTO{}, err
	}
	meta, evs, err := judge.ReadRun(dir, id)
	if err != nil {
		return runDTO{}, err
	}
	if key == "" {
		key = project.KeyOf(meta.Top)
	}
	return runDTO{RunMeta: meta, Project: key, Summary: summarizeRun(meta, evs)}, nil
}
