package adapter

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/bluebear-io/angry-bear/internal/judge"
)

// maxStreamLine is the longest line of the stream that is parsed: a tool
// result can be big. Longer lines are skipped.
const maxStreamLine = 10 << 20

// readLine returns the next line without its newline. A line longer than max
// is read to its end and returned as nil, so the lines after it still arrive.
func readLine(br *bufio.Reader, max int) ([]byte, error) {
	var line []byte
	tooLong := false
	for {
		chunk, err := br.ReadSlice('\n')
		if !tooLong {
			if len(line)+len(chunk) > max+1 {
				tooLong, line = true, nil
			} else {
				line = append(line, chunk...)
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if tooLong {
			return nil, err
		}
		if n := len(line); n > 0 && line[n-1] == '\n' {
			line = line[:n-1]
		}
		return line, err
	}
}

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
	br := bufio.NewReaderSize(r, 64<<10)
	var res *judge.SessionResult
	for {
		data, err := readLine(br, maxStreamLine)
		if out := parseStreamLine(data, on); out != nil {
			res = out
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if res != nil {
				return *res
			}
			return judge.SessionResult{Err: fmt.Errorf("reading claude output: %w", err)}
		}
	}
	if res != nil {
		return *res
	}
	return judge.SessionResult{Err: fmt.Errorf("claude output has no result")}
}

// parseStreamLine calls on for each tool call and text block of an assistant
// line, and returns the session result when the line is the result.
func parseStreamLine(data []byte, on func(judge.SessionEvent)) *judge.SessionResult {
	var line streamLine
	if len(data) == 0 || json.Unmarshal(data, &line) != nil {
		return nil
	}
	switch line.Type {
	case "assistant":
		if on == nil {
			return nil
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
			return nil
		}
		out := judge.SessionResult{Text: *line.Result, CostUSD: line.CostUSD}
		if line.IsError {
			out.Err = fmt.Errorf("claude reported an error: %s", *line.Result)
		}
		return &out
	}
	return nil
}
