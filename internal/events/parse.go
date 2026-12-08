// Package events parses the pipe-delimited event log written by angry-bear
// hooks. The TUI and the console share this one parser.
package events

import (
	"path/filepath"
	"strings"
	"time"
)

// LogPath returns the location of the global event log under home.
func LogPath(home string) string {
	return filepath.Join(home, ".angry-bear", "events.log")
}

// Event holds the structured fields extracted from a single event log line.
type Event struct {
	At       time.Time // Zero when the timestamp is not RFC3339
	Time     string    // HH:MM timestamp
	Action   string    // "BLOCK", "ALLOW", "LOAD", or "EXPIR"
	Project  string    // Project name
	Session  string    // Short session ID
	Agent    string    // "claude", "cursor", etc.
	Tool     string    // Tool name or "---" for LOAD events
	Skill    string    // Skill that triggered the event
	Path     string    // File path involved
	IsBlock  bool      // True if BLOCK action
	IsLoad   bool      // True if SKILL-LOAD event
	IsExpire bool      // True if SKILL-TTL expire event
	LineIdx  int       // Original index in eventLines
}

// Parse parses a single pipe-delimited event log line into an Event.
// Returns the parsed event and true on success, or a zero Event and false
// if the line cannot be parsed.
func Parse(line string, lineIdx int) (Event, bool) {
	parts := strings.Split(line, " | ")
	for j := range parts {
		parts[j] = strings.TrimSpace(parts[j])
	}

	ev := Event{LineIdx: lineIdx}

	// Extract HH:MM from RFC3339 timestamp (parts[0])
	if len(parts) > 0 && len(parts[0]) >= 16 {
		ev.Time = parts[0][11:16]
	}
	if at, err := time.Parse(time.RFC3339, parts[0]); err == nil {
		ev.At = at
	}

	if len(parts) >= 8 {
		// 8-col format: timestamp|project|agent|session|tool|path|action|skill
		ev.Project = parts[1]
		ev.Agent = parts[2]
		ev.Session = parts[3]
		ev.Tool = parts[4]
		ev.Path = parts[5]
		ev.Skill = parts[7]
	} else if len(parts) >= 7 {
		// 7-col format: timestamp|agent|session|tool|path|action|skill
		ev.Agent = parts[1]
		ev.Session = parts[2]
		ev.Tool = parts[3]
		ev.Path = parts[4]
		ev.Skill = parts[6]
	} else if len(parts) >= 6 {
		// 6-col format: timestamp|agent|tool|path|action|skill
		ev.Agent = parts[1]
		ev.Tool = parts[2]
		ev.Path = parts[3]
		ev.Skill = parts[5]
	} else {
		return Event{}, false
	}

	ev.IsBlock = strings.Contains(line, "| BLOCK")
	ev.IsLoad = strings.Contains(line, "SKILL-LOAD")
	ev.IsExpire = strings.Contains(line, "SKILL-TTL")

	if ev.IsBlock {
		ev.Action = "BLOCK"
	} else if ev.IsExpire {
		ev.Action = "EXPIR"
		ev.Tool = "SKILL-TTL"
		ev.Path = ""
	} else if ev.IsLoad {
		ev.Action = "LOAD"
		ev.Tool = "\u2014" // em-dash
		ev.Path = ""
	} else {
		ev.Action = "ALLOW"
	}

	return ev, true
}

// ParseAll parses all event lines into structured Event values.
// Lines that cannot be parsed are silently skipped.
func ParseAll(lines []string) []Event {
	var events []Event
	for i, line := range lines {
		if ev, ok := Parse(line, i); ok {
			events = append(events, ev)
		}
	}
	return events
}
