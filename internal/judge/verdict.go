package judge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const findingPrefix = "FINDING:"

// Severities of a violation.
const (
	SeverityBlock = "block"
	SeverityWarn  = "warn"
	SeverityAsk   = "ask"
)

// Violation is one finding of a judge session.
type Violation struct {
	File     string `json:"file"`
	Line     int    `json:"line,omitempty"`
	Skill    string `json:"skill"`
	Rule     string `json:"rule"`
	Why      string `json:"why"`
	Evidence string `json:"evidence,omitempty"`
	Severity string `json:"severity,omitempty"`
	Question string `json:"question,omitempty"`
	// Aspect is the checker's aspect, set by the judge (not the model).
	Aspect string `json:"aspect,omitempty"`
}

// Verdict is a judge session's answer, or a stored error verdict.
type Verdict struct {
	Verdict    string      `json:"verdict"`
	Violations []Violation `json:"violations"`
	Message    string      `json:"message,omitempty"`
	Seconds    int         `json:"seconds,omitempty"`
}

// Finding is one progress line a checker prints as it finds a violation.
type Finding struct {
	File     string
	Line     int
	Severity string
	Summary  string
}

// ParseFindingLine reads `FINDING: <file>[:<line>] <severity> <summary>`. A
// line with a brace is refused, so a finding can never pass for the verdict.
func ParseFindingLine(line string) (Finding, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), findingPrefix)
	if !ok || strings.ContainsAny(rest, "{}") {
		return Finding{}, false
	}
	parts := strings.Fields(rest)
	if len(parts) < 3 {
		return Finding{}, false
	}
	f := Finding{File: parts[0], Severity: parts[1], Summary: strings.Join(parts[2:], " ")}
	if i := strings.LastIndex(f.File, ":"); i > 0 {
		if n, err := strconv.Atoi(f.File[i+1:]); err == nil {
			f.File, f.Line = f.File[:i], n
		}
	}
	return f, true
}

// afterLastFinding is the text after the last line that starts with FINDING:
// (the whole text when there is none).
func afterLastFinding(text string) string {
	lines := strings.SplitAfter(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), findingPrefix) {
			return strings.Join(lines[i+1:], "")
		}
	}
	return text
}

// ParseVerdict reads a verdict object from a session's answer text: the first
// `{` to the last `}` after the last FINDING: line. It returns nil when there
// is none or it is not a pass / fail verdict.
func ParseVerdict(text string) *Verdict {
	text = afterLastFinding(text)
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil
	}
	var raw struct {
		Verdict    string       `json:"verdict"`
		Violations *[]Violation `json:"violations"`
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &raw); err != nil {
		return nil
	}
	if (raw.Verdict != "pass" && raw.Verdict != "fail") || raw.Violations == nil {
		return nil
	}
	return &Verdict{Verdict: raw.Verdict, Violations: *raw.Violations}
}

// Refuses reports whether a violation refuses the push: an "ask" does; any
// other not marked "warn" does only with its evidence.
func Refuses(v Violation) bool {
	if v.Severity == SeverityAsk {
		return true
	}
	return v.Severity != SeverityWarn && strings.TrimSpace(v.Evidence) != ""
}

// Decide splits a verdict's violations into what refuses the push and what
// only warns.
func Decide(v *Verdict) (blocks, warns []Violation) {
	for _, x := range v.Violations {
		if Refuses(x) {
			blocks = append(blocks, x)
		} else {
			warns = append(warns, x)
		}
	}
	return blocks, warns
}

func violationLine(x Violation) string {
	loc := x.File
	if x.Line > 0 {
		loc = fmt.Sprintf("%s:%d", x.File, x.Line)
	}
	s := fmt.Sprintf("- %s [%s] %s — %s", loc, x.Skill, x.Rule, x.Why)
	if x.Evidence != "" {
		s += " Evidence: " + x.Evidence
	}
	return s
}

func violationLines(vs []Violation) string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = violationLine(v)
	}
	return strings.Join(out, "\n")
}

// RefusalMessage is the refusal shown to the agent: each "ask" first, with
// the question to put to the user, then each violation to fix.
func RefusalMessage(blocks []Violation) string {
	var asks, fixes []Violation
	for _, b := range blocks {
		if b.Severity == SeverityAsk {
			asks = append(asks, b)
		} else {
			fixes = append(fixes, b)
		}
	}
	var parts []string
	if len(asks) > 0 {
		var qs []string
		for _, a := range asks {
			q := a.Question
			if q == "" {
				q = "keep your instruction and change this rule, or follow the rule?"
			}
			qs = append(qs, violationLine(a)+"\n  Ask the user: "+q)
		}
		parts = append(parts, "Commit judge: ASK THE USER. This push follows an instruction of the user that contradicts a rule. Do not decide it yourself: put each question below to the user, record their answer, then push again:\n"+strings.Join(qs, "\n"))
	}
	if len(fixes) > 0 {
		parts = append(parts, "Commit judge: FAIL. The push breaks these skill rules; fix them, then push again:\n"+violationLines(fixes))
	}
	parts = append(parts, OverrideHint)
	return strings.Join(parts, "\n\n")
}

// OverrideHint closes every refusal: the agent may override only after the
// user agrees.
const OverrideHint = "To push anyway, ask the user, then run the same command with `-o " + OverrideOption + "`."

// WarningsText is the text that hands the agent the warnings of a push.
func WarningsText(warns []Violation) string {
	return "Commit judge warnings (they did not block; fix them when you next touch these lines):\n" + violationLines(warns)
}

// VerdictKey is the key of a verdict: this exact change, its files, these
// versions of its skills and of the root judge's instruction files and, on a
// follow-up, the violations it checks.
func VerdictKey(top, diff string, files []File, skillText []string, instructions []ContextFile, previous []Violation) string {
	fj, _ := json.Marshal(files)
	cj, _ := json.Marshal(instructions)
	parts := append([]string{"push", top, diff, string(fj), string(cj)}, skillText...)
	if len(previous) > 0 {
		pj, _ := json.Marshal(previous)
		parts = append(parts, string(pj))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])[:32]
}
