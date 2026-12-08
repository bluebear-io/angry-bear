package adapter

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

// maxStreamLine is the longest line of the stream: a tool result can be big.
const maxStreamLine = 10 << 20

type streamLine struct {
	Type    string `json:"type"`
	Message struct {
		Content []struct {
			Type  string `json:"type"`
			Text  string `json:"text"`
			Name  string `json:"name"`
			Input struct {
				FilePath string `json:"file_path"`
				Path     string `json:"path"`
			} `json:"input"`
		} `json:"content"`
	} `json:"message"`
	Result  *string  `json:"result"`
	CostUSD *float64 `json:"total_cost_usd"`
	IsError bool     `json:"is_error"`
}

// ParseClaudeStream reads `claude -p --output-format stream-json --verbose`
// output: it calls on (when not nil) for each tool call and text block as it
// arrives, and returns the final result's text and cost.
func ParseClaudeStream(r io.Reader, on func(judge.SessionEvent)) judge.SessionResult {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), maxStreamLine)
	var res *judge.SessionResult
	for sc.Scan() {
		var line streamLine
		if json.Unmarshal(sc.Bytes(), &line) != nil {
			continue
		}
		switch line.Type {
		case "assistant":
			if on == nil {
				continue
			}
			for _, b := range line.Message.Content {
				switch b.Type {
				case "tool_use":
					path := b.Input.FilePath
					if path == "" {
						path = b.Input.Path
					}
					on(judge.SessionEvent{Kind: judge.EventToolUse, Tool: b.Name, Path: path})
				case "text":
					on(judge.SessionEvent{Kind: judge.EventText, Text: b.Text})
				}
			}
		case "result":
			if line.Result == nil {
				continue
			}
			out := judge.SessionResult{Text: *line.Result, CostUSD: line.CostUSD}
			if line.IsError {
				out.Err = fmt.Errorf("claude reported an error: %s", *line.Result)
			}
			res = &out
		}
	}
	if res != nil {
		return *res
	}
	if err := sc.Err(); err != nil {
		return judge.SessionResult{Err: fmt.Errorf("reading claude output: %w", err)}
	}
	return judge.SessionResult{Err: fmt.Errorf("claude output has no result")}
}
