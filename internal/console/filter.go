package console

import (
	"errors"
	"net/http"
	"time"
)

// filter selects the events and runs a request is about. An empty set of
// projects or agents means all of them.
type filter struct {
	projects map[string]bool
	agents   map[string]bool
	since    time.Time
}

func parseFilter(r *http.Request, now time.Time) (filter, error) {
	f := parseSelection(r)
	switch r.URL.Query().Get("range") {
	case "", "24h":
		f.since = now.Add(-24 * time.Hour)
	case "7d":
		f.since = now.Add(-7 * 24 * time.Hour)
	default:
		return filter{}, errors.New("range must be 24h or 7d")
	}
	return f, nil
}

// parseSelection reads the project and agent sets only, for endpoints that
// ignore the time range.
func parseSelection(r *http.Request) filter {
	q := r.URL.Query()
	f := filter{projects: map[string]bool{}, agents: map[string]bool{}}
	for _, key := range q["project"] {
		f.projects[key] = true
	}
	for _, agent := range q["agent"] {
		f.agents[agent] = true
	}
	return f
}

// matchProject hides a skipped project even when it is listed, so its old
// events stay out of every view.
func (f filter) matchProject(key string, skipped bool) bool {
	if skipped {
		return false
	}
	return len(f.projects) == 0 || f.projects[key]
}
