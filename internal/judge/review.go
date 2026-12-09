package judge

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// How a reviewed file fared against its checker.
const (
	FileFail = "fail"
	FileWarn = "warn"
	FilePass = "pass"
)

// ReviewComment is one finding on a reviewed file. A checker's own finding
// line has no rule or why: its summary is the Rule.
type ReviewComment struct {
	Line     int    `json:"line,omitempty"`
	Severity string `json:"severity,omitempty"`
	// Blocks is whether the finding refuses the push.
	Blocks   bool   `json:"blocks"`
	Rule     string `json:"rule"`
	Why      string `json:"why,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	// Dropped marks a checker's finding the parent judge left out of its verdict.
	Dropped bool `json:"dropped,omitempty"`
}

// ReviewLine is a patch line with the findings that name it.
type ReviewLine struct {
	PatchLine
	Comments []ReviewComment `json:"comments,omitempty"`
}

// ReviewHunk is a hunk of a reviewed file.
type ReviewHunk struct {
	Header string       `json:"header"`
	Lines  []ReviewLine `json:"lines"`
}

// ReviewFile is one file a checker was given, with its diff and findings.
type ReviewFile struct {
	Path    string `json:"path"`
	OldPath string `json:"old_path,omitempty"`
	Change  string `json:"change,omitempty"`
	Status  string `json:"status"`
	// Findings counts the file's findings, less those the parent dropped.
	Findings int `json:"findings"`
	Dropped  int `json:"dropped"`
	// Rules are the distinct rules its kept findings name, in order.
	Rules []string `json:"rules"`
	// Comments are the findings with no line, or a line outside the diff.
	Comments []ReviewComment `json:"comments"`
	Hunks    []ReviewHunk    `json:"hunks"`
}

// CheckerReview is what one checker of a run was given and what it found,
// file by file.
type CheckerReview struct {
	Index  int    `json:"index"`
	Skill  string `json:"skill"`
	Aspect string `json:"aspect"`
	// Rule is the aspect text the checker judged against, as the run recorded it.
	Rule string `json:"rule"`
	// DiffKept is false for a run recorded before the judge kept patches.
	DiffKept bool         `json:"diff_kept"`
	Files    []ReviewFile `json:"files"`
}

// ReviewChecker joins checker n of a run (in dir, the runs directory) to its
// kept patch and findings. Once the parent judge has given its verdict, the
// verdict's violations for the checker are its findings, and the checker's
// own finding lines the verdict has no violation for are marked dropped.
// Until then, or when the run ended in an error, its finding lines are its
// findings.
func ReviewChecker(dir string, meta RunMeta, events []RunEvent, n int) (CheckerReview, error) {
	if n < 0 || n >= len(meta.Checkers) {
		return CheckerReview{}, fmt.Errorf("run %s has no checker %d", meta.ID, n)
	}
	c := meta.Checkers[n]
	review := CheckerReview{Index: n, Skill: c.Skill, Aspect: c.Aspect.Name, Rule: c.Aspect.Text}
	var patch []PatchFile
	if c.Patch != "" {
		if filepath.Base(c.Patch) != c.Patch || c.Patch == ".." {
			return CheckerReview{}, fmt.Errorf("run %s checker %d: patch %q is outside the run", meta.ID, n, c.Patch)
		}
		data, err := os.ReadFile(filepath.Join(dir, meta.ID, c.Patch))
		if err != nil {
			return CheckerReview{}, fmt.Errorf("reading run %s checker %d patch: %w", meta.ID, n, err)
		}
		patch = ParsePatch(string(data))
		review.DiffKept = true
	}
	known := knownPaths(meta, patch)
	byFile := commentsByFile(meta, events, n, known)
	var paths []string
	for _, f := range c.Files {
		paths = append(paths, f.Path)
	}
	for _, comments := range byFile.order {
		if !slices.Contains(paths, comments) {
			paths = append(paths, comments)
		}
	}
	for _, path := range paths {
		review.Files = append(review.Files, reviewFile(path, patch, byFile.comments[path]))
	}
	return review, nil
}

type fileComments struct {
	comments map[string][]ReviewComment
	// order is the files in the order their first finding came.
	order []string
}

func (fc *fileComments) add(file string, c ReviewComment) {
	if _, ok := fc.comments[file]; !ok {
		fc.order = append(fc.order, file)
	}
	fc.comments[file] = append(fc.comments[file], c)
}

func commentsByFile(meta RunMeta, events []RunEvent, n int, known []string) fileComments {
	findings := map[int][]RunEvent{}
	var verdict *Verdict
	for _, e := range events {
		switch {
		case e.Type == EventFinding && e.CheckerIndex != nil:
			e.File = normalizePath(meta.Top, e.File, known)
			findings[*e.CheckerIndex] = append(findings[*e.CheckerIndex], e)
		case e.Type == EventVerdict && e.Verdict != nil:
			verdict = e.Verdict
		}
	}
	weighed := verdict != nil && verdict.Verdict != "error"
	out := fileComments{comments: map[string][]ReviewComment{}}
	var kept []Violation
	if weighed {
		for _, v := range verdict.Violations {
			v.File = normalizePath(meta.Top, v.File, known)
			if !slices.Contains(owners(meta, v, findings), n) {
				continue
			}
			kept = append(kept, v)
			out.add(v.File, ReviewComment{
				Line: v.Line, Severity: v.Severity, Blocks: Refuses(v),
				Rule: v.Rule, Why: v.Why, Evidence: v.Evidence,
			})
		}
	}
	for _, e := range findings[n] {
		inVerdict := slices.ContainsFunc(kept, func(v Violation) bool { return v.File == e.File && v.Line == e.Line })
		if inVerdict {
			continue
		}
		out.add(e.File, ReviewComment{
			Line: e.Line, Severity: e.Severity, Rule: e.Summary,
			Blocks:  !weighed && (e.Severity == SeverityBlock || e.Severity == SeverityAsk),
			Dropped: weighed,
		})
	}
	return out
}

// owners are the checkers a verdict's violation belongs to. The parent
// judge's violations name a skill but no aspect, and every unmerged aspect of
// a skill is given the same files, so with several checkers of the skill a
// violation goes to those that found the same file and line, else to those
// whose aspect text holds its rule. Findings' files must be normalized.
func owners(meta RunMeta, v Violation, findings map[int][]RunEvent) []int {
	var same []int
	for i, c := range meta.Checkers {
		switch {
		case v.Aspect != "" && c.Aspect.Name == v.Aspect:
			return []int{i}
		case v.Aspect == "" && c.Skill == v.Skill:
			same = append(same, i)
		}
	}
	if len(same) == 1 {
		files := meta.Checkers[same[0]].Files
		if slices.ContainsFunc(files, func(f File) bool { return f.Path == v.File }) {
			return same
		}
		return nil
	}
	var found, ruled []int
	rule := strings.TrimSpace(v.Rule)
	for _, i := range same {
		if slices.ContainsFunc(findings[i], func(e RunEvent) bool { return e.File == v.File && e.Line == v.Line }) {
			found = append(found, i)
		}
		if rule != "" && strings.Contains(meta.Checkers[i].Aspect.Text, rule) {
			ruled = append(ruled, i)
		}
	}
	if len(found) > 0 {
		return found
	}
	return ruled
}

// knownPaths are the repository paths a run's findings can name: every
// checker's files and the kept patch's.
func knownPaths(meta RunMeta, patch []PatchFile) []string {
	var known []string
	for _, c := range meta.Checkers {
		for _, f := range c.Files {
			known = append(known, f.Path)
		}
	}
	for _, f := range patch {
		known = append(known, f.Path)
	}
	return known
}

// normalizePath turns a path a model wrote into the repository path the
// diff uses: relative to top, without "./", and without a diff's "a/" or
// "b/" unless that names a real directory of a known path.
func normalizePath(top, path string, known []string) string {
	p := strings.TrimSpace(path)
	if filepath.IsAbs(p) && top != "" {
		rel, err := filepath.Rel(top, p)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			p = filepath.ToSlash(rel)
		}
	}
	for strings.HasPrefix(p, "./") {
		p = p[2:]
	}
	if slices.Contains(known, p) {
		return p
	}
	for _, prefix := range []string{"a/", "b/"} {
		rest, ok := strings.CutPrefix(p, prefix)
		if ok && slices.Contains(known, rest) {
			return rest
		}
	}
	return p
}

func reviewFile(path string, patch []PatchFile, comments []ReviewComment) ReviewFile {
	f := ReviewFile{Path: path, Status: FilePass, Rules: []string{}, Comments: []ReviewComment{}, Hunks: []ReviewHunk{}}
	for _, c := range comments {
		if c.Dropped {
			f.Dropped++
			continue
		}
		f.Findings++
		if !slices.Contains(f.Rules, c.Rule) {
			f.Rules = append(f.Rules, c.Rule)
		}
		switch {
		case c.Blocks:
			f.Status = FileFail
		case f.Status == FilePass:
			f.Status = FileWarn
		}
	}
	at := map[int]*ReviewLine{}
	for _, pf := range patch {
		if pf.Path != path {
			continue
		}
		f.OldPath, f.Change = pf.OldPath, pf.Change
		for _, h := range pf.Hunks {
			rh := ReviewHunk{Header: h.Header, Lines: make([]ReviewLine, len(h.Lines))}
			for i, l := range h.Lines {
				rh.Lines[i] = ReviewLine{PatchLine: l}
			}
			f.Hunks = append(f.Hunks, rh)
		}
	}
	for hi := range f.Hunks {
		for li := range f.Hunks[hi].Lines {
			line := &f.Hunks[hi].Lines[li]
			if line.New > 0 {
				at[line.New] = line
			}
		}
	}
	for _, c := range comments {
		line, ok := at[c.Line]
		if c.Line > 0 && ok {
			line.Comments = append(line.Comments, c)
		} else {
			f.Comments = append(f.Comments, c)
		}
	}
	return f
}
