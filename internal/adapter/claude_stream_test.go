package adapter

import (
	"os"
	"strings"
	"testing"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

func TestParseClaudeStreamFromCapture(t *testing.T) {
	f, err := os.Open("testdata/claude_stream.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var events []judge.SessionEvent
	res := ParseClaudeStream(f, func(e judge.SessionEvent) { events = append(events, e) })
	if res.Err != nil || res.Text != `{"verdict":"pass","violations":[]}` {
		t.Errorf("result = %+v", res)
	}
	if res.CostUSD == nil || *res.CostUSD != 0.1507299 {
		t.Errorf("cost = %v", res.CostUSD)
	}
	var read, text bool
	for _, e := range events {
		if e.Kind == "tool_use" && e.Tool == "Read" && strings.HasSuffix(e.Path, "README.md") {
			read = true
		}
		if e.Kind == "text" && e.Text != "" {
			text = true
		}
	}
	if !read || !text {
		t.Errorf("events lack the Read of README.md or the text: %+v", events)
	}
}

func TestParseClaudeStreamError(t *testing.T) {
	res := ParseClaudeStream(strings.NewReader(`{"type":"result","is_error":true,"result":"limit reached"}`+"\n"), nil)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "limit reached") {
		t.Errorf("an error result is an error: %+v", res)
	}
}

func TestParseClaudeStreamWithoutResult(t *testing.T) {
	res := ParseClaudeStream(strings.NewReader("not json\n"+`{"type":"assistant","message":{"content":[]}}`+"\n"), nil)
	if res.Err == nil {
		t.Errorf("a stream with no result is an error: %+v", res)
	}
}

func TestParseClaudeStreamGrepPath(t *testing.T) {
	line := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Grep","input":{"pattern":"x","path":"internal"}}]}}` + "\n"
	var got judge.SessionEvent
	ParseClaudeStream(strings.NewReader(line), func(e judge.SessionEvent) { got = e })
	if got.Tool != "Grep" || got.Path != "internal" {
		t.Errorf("event = %+v", got)
	}
}

func TestParseClaudeStreamSkipsOverLongLine(t *testing.T) {
	long := `{"type":"user","content":"` + strings.Repeat("x", maxStreamLine) + `"}` + "\n"
	r := strings.NewReader(long + `{"type":"result","result":"done","total_cost_usd":0.5}` + "\n")
	res := ParseClaudeStream(r, nil)
	if res.Err != nil || res.Text != "done" || res.CostUSD == nil || *res.CostUSD != 0.5 {
		t.Errorf("the result after an over-long line is read: %+v", res)
	}
	if r.Len() != 0 {
		t.Errorf("%d bytes left unread: the CLI would block writing them", r.Len())
	}
}
