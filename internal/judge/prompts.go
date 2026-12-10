package judge

import (
	"fmt"
	"strings"
)

// DefaultSeverityPolicy says what each severity means, for every session.
const DefaultSeverityPolicy = `Each violation has a "severity". "block" is only for:
(a) a correctness bug or a behaviour change the task did not ask for;
(b) a data-safety or security risk;
(c) a clear violation of a written rule in a loaded skill or of a principle in the repository's instruction files (AGENTS.md, CLAUDE.md and the files picked for the judge), where the code or plan breaks it, not just its wording;
(d) a plan or spec that cannot be executed as written: a missing proof, a step that cannot run, a test that cannot fail first.
Every "block" must carry "evidence": the line, plus the concrete failing case or the exact rule text it breaks. A "block" without evidence counts as "warn".
Everything else is "warn" and never blocks: wording, prose style, formatting, naming taste the lint does not enforce, extra nice-to-haves, or "could be cleaner".
When unsure whether something is a real problem, warn.
Never ask for anything the task, the skills and the repository's instruction files do not already require.`

// LineNumbers tells a session how to read the numbered diffs.
const LineNumbers = `Each line of a diff starts with its line number in the new file ("  12 | +code"; a removed line has none). Report that number as "line": never count lines of the diff itself.`

// NoNewHunting limits a follow-up to the earlier findings and the fix.
const NoNewHunting = "No new hunting in lines the fix did not change: a problem there that the previous refusal did not name is not reported."

const checkerFormat = `As you find each violation, first print one line: FINDING: <file>:<line> <severity> <one-line summary> (no braces).
After all FINDING lines, end with ONLY this JSON object:
{"verdict":"pass"|"fail","violations":[{"file":"<repo path>","line":<number or 0>,"skill":"<skill>","rule":"<the rule, quoted>","why":"<what the change does against it>","evidence":"<for a block: the failing case or the exact rule text broken>","severity":"block"|"warn"}]}
"verdict" is "fail" exactly when a "block" violation exists.`

// CheckerPrompt is one checker's prompt: only its aspect's rules, against the
// change's added and changed lines (on a follow-up, the lines changed since
// the last run).
func CheckerPrompt(policy, top string, c Checker, followUp *FollowUp) string {
	fileLines := make([]string, len(c.Files))
	for i, f := range c.Files {
		fileLines[i] = "- " + f.Path
	}
	planStep := ""
	if plans := c.Plans; len(plans) > 0 {
		planStep = fmt.Sprintf("\nPlans and specs (%s): a new one's whole text is in the diff; for an edited one, read only the sections around its changed lines that your rules concern. A plan decides what the code will be: report each place where following it as written would break a rule of this aspect. For a plan, \"line\" is the line in the plan file.", strings.Join(plans, ", "))
	}
	what := fmt.Sprintf("The change is in %s (what the push sends). Judge its added and changed lines, and the code around them; removed lines are not judged.", c.DiffFile)
	if followUp != nil {
		what = fmt.Sprintf("Judge only the lines the delta adds or changes, in %s (the whole change, for context only, is in %s): the rest was judged before. %s", followUp.DeltaFile, c.DiffFile, NoNewHunting)
	}
	return fmt.Sprintf(`You are one checker of the commit judge. Your only job is the rules of one aspect, %q, printed below. Report only violations of this aspect's rules: another aspect's rules are checked by another checker, so a problem no rule below states is not yours to report.

%s Read only the files and line ranges you need with targeted reads; never read whole long files or run broad searches; do not re-read. The files are in %s.%s

Where the change follows an instruction a plan, spec or commit message records as the user's ("the user: ..."), still report the violation, and say so in "why": the parent judge decides it.

The aspect's rules (%s):
%s

Changed files:
%s

Name the skill (%s) and quote the rule in each violation. %s

%s

%s`, c.Aspect.Name, what, top, planStep, c.Aspect.Name, c.Aspect.Text, strings.Join(fileLines, "\n"), c.Skill, LineNumbers, policy, checkerFormat)
}

// Principle is a skill's principles, for the parent.
type Principle struct {
	Skill string `json:"skill"`
	Text  string `json:"text"`
}

// Ported names files not judged because they are a verified port.
type Ported struct {
	Files  []string `json:"files"`
	Source string   `json:"source"`
}

// ParentInput is what the parent judge's prompt is made of.
type ParentInput struct {
	Policy      string        `json:"policy"`
	Top         string        `json:"top"`
	Principles  []Principle   `json:"principles"`
	Context     []ContextFile `json:"context"`
	Files       []File        `json:"files"`
	DiffFile    string        `json:"diff_file"`
	Ported      *Ported       `json:"ported,omitempty"`
	RequirePlan bool          `json:"require_plan,omitempty"`
	PlanDirs    []string      `json:"plan_dirs,omitempty"`
}

// askFirst is how every final judge treats a user's instruction that
// contradicts a rule.
const askFirst = `FIRST: when a change follows an instruction of the user that contradicts a rule, and no rule settles it, you never decide it — it becomes a question for the user. You cannot see the conversation, so a plan, spec or commit message records the user's instructions ("the user: ..."). Report such a change with severity "ask", name the rule it contradicts, and put in "question" the one plain question the user must answer. When the plan records the user's answer, it is settled: report nothing.`

const finalFormat = `A severity may also be "ask" (the first paragraph and step %d).

Answer with ONLY one JSON object and nothing else, the final report:
{"verdict":"pass"|"fail","violations":[{"file":"<repo path>","line":<number or 0>,"skill":"<skill or instruction file path>","rule":"<the rule, quoted>","why":"<what the change does against it>","evidence":"<for a block: the failing case or the exact rule text broken>","severity":"block"|"warn"|"ask","question":"<only for ask: the question for the user>"}]}
"verdict" is "fail" exactly when a "block" or "ask" violation exists.`

// finalNotes are a final judge's optional steps and notes: the plan step
// (numbered step), the follow-up and the verified port.
func finalNotes(in ParentInput, followUp *FollowUp, step int) string {
	out := ""
	if in.RequirePlan {
		out += fmt.Sprintf("\n%d. A push of code is one task of a plan (in %s). Find the plan and the task this push carries out. A push of code that no plan task covers, or that holds work no task names, is a \"block\" (skill \"plan\", rule \"One push per task\"). A push of only a spec or plan is exempt.", step, strings.Join(in.PlanDirs, ", "))
	}
	if followUp != nil {
		out += fmt.Sprintf("\n\nThis is a follow-up. The previous run refused the work for:\n%s\nThe changes since that run are in %s. Check each previous violation: one still there is reported again; a fixed one is not. Judge nothing else of the change again: step 2 applies only to the lines the delta adds or changes. %s", violationLines(followUp.Violations), followUp.DeltaFile, NoNewHunting)
	}
	if in.Ported != nil && len(in.Ported.Files) > 0 {
		out += fmt.Sprintf("\n\nNot judged here: %s — a verified port, identical to %s, which already passed the judge.", strings.Join(in.Ported.Files, ", "), in.Ported.Source)
	}
	return out
}

func instructionFiles(in ParentInput) string {
	if len(in.Context) == 0 {
		return "(none)"
	}
	cs := make([]string, len(in.Context))
	for i, f := range in.Context {
		cs[i] = "### " + f.Path + "\n" + f.Text
	}
	return strings.Join(cs, "\n\n")
}

// ParentPrompt is the parent judge's prompt: every checker's findings, the
// skills' principles and the repository's instruction files; it settles the findings
// and writes the final verdict.
func ParentPrompt(in ParentInput, findings []Violation, followUp *FollowUp) string {
	fileLines := make([]string, len(in.Files))
	for i, f := range in.Files {
		fileLines[i] = fmt.Sprintf("- %s: %s", f.Path, strings.Join(f.Skills, ", "))
	}
	findingLines := "(no checker found a violation)"
	if len(findings) > 0 {
		ls := make([]string, len(findings))
		for i, x := range findings {
			sev := x.Severity
			if sev == "" {
				sev = SeverityBlock
			}
			label := x.Aspect
			if label == "" {
				label = x.Skill
			}
			ls[i] = fmt.Sprintf("- [%s] %s (%s)", label, strings.TrimPrefix(violationLine(x), "- "), sev)
		}
		findingLines = strings.Join(ls, "\n")
	}
	principles := "(none)"
	if len(in.Principles) > 0 {
		ps := make([]string, len(in.Principles))
		for i, p := range in.Principles {
			ps[i] = "### " + p.Skill + "\n" + p.Text
		}
		principles = strings.Join(ps, "\n\n")
	}
	return fmt.Sprintf(`%s

You are the parent judge of the commit judge. Checkers, each holding one aspect of the detailed rules, have judged this push; their findings are below. You hold the high level: the principles of every skill that applies, and the repository's instruction files. You do not re-check the detailed rules.

1. Read the change in %s (read the files in %s where you need more). %s
2. Judge the change as a whole against the principles and the instruction files below; add a finding where it breaks one (name the skill, or the instruction file's path, and quote the principle).
3. Remove duplicates: two findings that name one problem become one.
4. Weigh each finding by the severity rules below: a "block" that is one of (a)–(d) and carries its evidence stays "block". A checker's "block" with no evidence, or one that is really a style point, becomes "warn". A finding that asks for something no task, skill or instruction file requires is dropped.
5. Where two findings ask opposite things, settle them by the principles and keep the one that follows them. Report "ask" only for a real conflict between an instruction of the user and a written rule, and only when no rule settles it.%s

Changed files and the skills that apply to them:
%s

The checkers' findings:
%s

The principles of the skills that apply:
%s

The repository's instruction files, each under its path:
%s

%s
`+finalFormat,
		askFirst, in.DiffFile, in.Top, LineNumbers, finalNotes(in, followUp, 6),
		strings.Join(fileLines, "\n"), findingLines, principles, instructionFiles(in), in.Policy, 5)
}

// RootOnlyPrompt is the prompt of a push no skill covers: the root judge
// alone judges the whole change against the repository's instruction files
// and writes the final verdict.
func RootOnlyPrompt(in ParentInput, followUp *FollowUp) string {
	fileLines := make([]string, len(in.Files))
	for i, f := range in.Files {
		fileLines[i] = "- " + f.Path
	}
	return fmt.Sprintf(`%s

You are the root judge of the commit judge. This repository maps no files to skills, so no checker ran: you alone judge the push against the repository's instruction files below.

1. Read the change in %s (read the files in %s where you need more). %s
2. Judge the change against the instruction files below; report each place where it breaks one (put the instruction file's path in "skill" and quote its rule).
3. Weigh each finding by the severity rules below: a "block" must be one of (a)–(d) and carry its evidence, else it is "warn". Report nothing the task and the instruction files do not require.
4. Report "ask" only for a real conflict between an instruction of the user and a written rule, and only when no rule settles it.%s

Changed files:
%s

The repository's instruction files, each under its path:
%s

%s
`+finalFormat,
		askFirst, in.DiffFile, in.Top, LineNumbers, finalNotes(in, followUp, 5),
		strings.Join(fileLines, "\n"), instructionFiles(in), in.Policy, 4)
}
