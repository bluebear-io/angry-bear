package console

import (
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestParseFilter(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		query        string
		wantProjects map[string]bool
		wantAgents   map[string]bool
		wantSince    time.Time
		wantErr      string
	}{
		{name: "no params", query: "", wantSince: now.Add(-24 * time.Hour)},
		{name: "two projects", query: "project=a&project=b", wantProjects: map[string]bool{"a": true, "b": true}, wantSince: now.Add(-24 * time.Hour)},
		{name: "agent", query: "agent=cursor", wantAgents: map[string]bool{"cursor": true}, wantSince: now.Add(-24 * time.Hour)},
		{name: "seven days", query: "range=7d", wantSince: now.Add(-168 * time.Hour)},
		{name: "unsupported range", query: "range=30d", wantErr: "range must be 24h or 7d"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/api/events?"+tt.query, nil)
			got, err := parseFilter(r, now)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got.projects) != len(tt.wantProjects) || (len(tt.wantProjects) > 0 && !reflect.DeepEqual(got.projects, tt.wantProjects)) {
				t.Errorf("projects = %v, want %v", got.projects, tt.wantProjects)
			}
			if len(got.agents) != len(tt.wantAgents) || (len(tt.wantAgents) > 0 && !reflect.DeepEqual(got.agents, tt.wantAgents)) {
				t.Errorf("agents = %v, want %v", got.agents, tt.wantAgents)
			}
			if !got.since.Equal(tt.wantSince) {
				t.Errorf("since = %v, want %v", got.since, tt.wantSince)
			}
		})
	}
}

func TestMatchProject(t *testing.T) {
	tests := []struct {
		name     string
		projects map[string]bool
		key      string
		skipped  bool
		want     bool
	}{
		{name: "empty filter matches", key: "a", want: true},
		{name: "listed", projects: map[string]bool{"a": true}, key: "a", want: true},
		{name: "not listed", projects: map[string]bool{"b": true}, key: "a", want: false},
		{name: "skipped hidden", key: "a", skipped: true, want: false},
		{name: "skipped and listed hidden", projects: map[string]bool{"a": true}, key: "a", skipped: true, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filter{projects: tt.projects}.matchProject(tt.key, tt.skipped)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
