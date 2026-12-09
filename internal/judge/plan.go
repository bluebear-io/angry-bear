package judge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// File is a changed file and the skills it falls under.
type File struct {
	Path   string   `json:"path"`
	Skills []string `json:"skills"`
}

// Checker is one checker session: one aspect (or a skill's merged aspects)
// over the files of that skill in one group.
type Checker struct {
	Skill  string `json:"skill"`
	Aspect Aspect `json:"aspect"`
	Files  []File `json:"files"`
	// Plans are the checker's plan files, as absolute paths.
	Plans     []string `json:"plans,omitempty"`
	DiffFile  string   `json:"diff_file,omitempty"`
	DeltaFile string   `json:"delta_file,omitempty"`
	// Patch is the run's own copy of DiffFile, a file name in the run dir:
	// the state dir's patches are rewritten by the next push. Empty in runs
	// recorded before the judge kept them.
	Patch string `json:"patch,omitempty"`
}

// MergedAspect is one aspect holding all of a skill's aspects.
func MergedAspect(aspects []Aspect) Aspect {
	texts := make([]string, len(aspects))
	for i, a := range aspects {
		texts[i] = a.Text
	}
	prefix := strings.SplitN(aspects[0].Name, ":", 2)[0]
	return Aspect{Skill: aspects[0].Skill, Name: fmt.Sprintf("%s: all %d aspects", prefix, len(aspects)), Text: strings.Join(texts, "\n\n")}
}

var mergedNameRe = regexp.MustCompile(`: all \d+ aspects$`)

// CheckerInput is what BuildCheckers plans from.
type CheckerInput struct {
	Groups     [][]File
	Split      map[string]SkillSplit
	LinesOf    func(path string) int
	IsPlan     func(path string) bool
	PlanSkills map[string]bool
	MergeUnder int
}

// BuildCheckers plans the fewest checkers: per group, one per skill a file of
// the group falls under, with only that skill's files; one holding all its
// aspects when those files change at most MergeUnder lines (a code skill
// counts only code files), else one per aspect; never two for the same aspect
// on the same files. naive is how many one per aspect would have been.
func BuildCheckers(in CheckerInput) (checkers []Checker, naive int) {
	seen := map[string]bool{}
	for _, g := range in.Groups {
		var skills []string
		for _, f := range g {
			skills = append(skills, f.Skills...)
		}
		for _, sk := range uniqueSorted(skills) {
			aspects := in.Split[sk].Aspects
			var files []File
			for _, f := range g {
				if contains(f.Skills, sk) {
					files = append(files, f)
				}
			}
			if len(aspects) == 0 || len(files) == 0 {
				continue
			}
			naive += len(aspects)
			changed := 0
			for _, f := range files {
				if in.PlanSkills[sk] || !in.IsPlan(f.Path) {
					changed += in.LinesOf(f.Path)
				}
			}
			chosen := aspects
			if len(aspects) > 1 && changed <= in.MergeUnder {
				chosen = []Aspect{MergedAspect(aspects)}
			}
			for _, a := range chosen {
				id := a.Name + "\x00" + pathsKey(files)
				if seen[id] {
					continue
				}
				seen[id] = true
				checkers = append(checkers, Checker{Skill: sk, Aspect: a, Files: files})
			}
		}
	}
	return checkers, naive
}

func pathsKey(files []File) string {
	ps := make([]string, len(files))
	for i, f := range files {
		ps[i] = f.Path
	}
	return strings.Join(ps, "\x00")
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// CheckerDiff is the diff a checker reads: only its own files' parts.
func CheckerDiff(files []File, byFile map[string]string) string {
	var b strings.Builder
	for _, f := range files {
		b.WriteString(byFile[f.Path])
	}
	return b.String()
}

// CheckersBySkill counts checkers per skill.
func CheckersBySkill(checkers []Checker) map[string]int {
	out := map[string]int{}
	for _, c := range checkers {
		out[c.Skill]++
	}
	return out
}

// Costs are the average costs of a checker and a parent session.
type Costs struct {
	Checker float64
	Parent  float64
}

// logRow is a session's log line as far as costs need it.
type logRow struct {
	Model  string   `json:"model"`
	Effort string   `json:"effort"`
	Judge  string   `json:"judge"`
	Cost   *float64 `json:"cost"`
}

// AverageCosts is the logged average cost of a checker and of a parent (the
// last 500 of each) run at the given model and effort, or the model's
// built-in session cost when the log has none. Sessions logged before efforts
// were never match.
func AverageCosts(logFile, checkerModel, checkerEffort, parentModel, parentEffort string) (Costs, error) {
	checkerDefault, ok := engine.FindJudgeModel(checkerModel)
	if !ok {
		return Costs{}, fmt.Errorf("checker model %q is not a judge model", checkerModel)
	}
	parentDefault, ok := engine.FindJudgeModel(parentModel)
	if !ok {
		return Costs{}, fmt.Errorf("parent model %q is not a judge model", parentModel)
	}
	costs := Costs{Checker: checkerDefault.SessionUSD, Parent: parentDefault.SessionUSD}
	f, err := os.Open(logFile)
	if err != nil {
		return costs, nil
	}
	defer f.Close()
	var checker, parent []float64
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var r logRow
		if json.Unmarshal(sc.Bytes(), &r) != nil || r.Model == "" || r.Cost == nil {
			continue
		}
		switch {
		case r.Judge == "parent" && r.Model == parentModel && r.Effort == parentEffort:
			parent = append(parent, *r.Cost)
		case r.Judge != "parent" && r.Model == checkerModel && r.Effort == checkerEffort:
			checker = append(checker, *r.Cost)
		}
	}
	if avg, ok := lastAverage(checker, 500); ok {
		costs.Checker = avg
	}
	if avg, ok := lastAverage(parent, 500); ok {
		costs.Parent = avg
	}
	return costs, nil
}

func lastAverage(xs []float64, n int) (float64, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	if len(xs) > n {
		xs = xs[len(xs)-n:]
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), true
}

// EstimateUSD is a run's estimate: each checker at the average (a merged one
// at 1.5 times it), and the parent.
func EstimateUSD(checkers []Checker, c Costs) float64 {
	sum := c.Parent
	for _, ch := range checkers {
		w := 1.0
		if mergedNameRe.MatchString(ch.Aspect.Name) {
			w = 1.5
		}
		sum += w * c.Checker
	}
	return sum
}

// BudgetRefusal returns the refusal of a planned run over the budget (a task
// too big for one push), or "" when it fits.
func BudgetRefusal(checkers []Checker, estUSD float64, files []File, maxCheckers int, maxUSD float64) string {
	if len(checkers) <= maxCheckers && estUSD <= maxUSD {
		return ""
	}
	order := []string{}
	byKey := map[string][]string{}
	for _, f := range files {
		k := strings.Join(f.Skills, ", ")
		if _, ok := byKey[k]; !ok {
			order = append(order, k)
		}
		byKey[k] = append(byKey[k], f.Path)
	}
	var lines []string
	for _, k := range order {
		lines = append(lines, fmt.Sprintf("- %s: %s", k, strings.Join(byKey[k], ", ")))
	}
	counts := CheckersBySkill(checkers)
	skills := make([]string, 0, len(counts))
	for s := range counts {
		skills = append(skills, s)
	}
	sort.Strings(skills)
	by := make([]string, len(skills))
	for i, s := range skills {
		by[i] = fmt.Sprintf("%s ×%d", s, counts[s])
	}
	limit := fmt.Sprintf("%d checkers", maxCheckers)
	if !math.IsInf(maxUSD, 1) {
		limit += fmt.Sprintf(" and $%g", maxUSD)
	}
	return fmt.Sprintf(`Commit judge: this task is too big for one push. Judging it would take %d checkers (%s), about $%.2f; one push may take at most %s. Not judged, not pushed.
The files, by the skills they fall under:
%s
Split the work into smaller tasks, each its own push: by area (one folder or service at a time) or by skill (the files of one line above together), keeping each task small enough to review on its own.`,
		len(checkers), strings.Join(by, ", "), estUSD, limit, strings.Join(lines, "\n"))
}
