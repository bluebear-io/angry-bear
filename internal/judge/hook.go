package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bluebear-io/angry-bear/internal/engine"
)

// Input is a normalized hook call.
type Input struct {
	// Post is true for the call after the tool ran (PostToolUse).
	Post    bool
	Session string
	Command string
	Cwd     string
}

// Decision is the hook's answer.
type Decision struct {
	// Deny refuses the command with Message.
	Deny    bool
	Message string
	// Context is text handed to the agent after the command ran.
	Context string
}

// Env is what the hook needs from the outside.
type Env struct {
	// Load returns the settings and the enforcement rules of the repository
	// at top.
	Load func(top string) (Settings, []engine.MatchedRule, error)
	// Start starts the background run of a job file.
	Start func(jobFile string) error
}

func allow() Decision                   { return Decision{} }
func deny(msg string) Decision          { return Decision{Deny: true, Message: msg} }
func denyf(f string, a ...any) Decision { return deny(fmt.Sprintf(f, a...)) }

// Hook decides a hook call: it allows anything that is not a push of a
// repository with the judge on, and judges a push in the background.
func Hook(in Input, env Env) Decision {
	if in.Command == "" || !IsPush(in.Command) {
		return allow()
	}
	top := gitLine(CommandDir(in.Command, in.Cwd), "rev-parse", "--show-toplevel")
	if top == "" {
		return allow()
	}
	s, rules, err := env.Load(top)
	if err != nil || !s.Enabled {
		return allow()
	}
	store := NewStore(s.StateDir)
	session := in.Session
	if session == "" {
		session = "unknown"
	}
	if in.Post {
		warns := store.TakeWarnings(session, top)
		if len(warns) == 0 {
			return allow()
		}
		return Decision{Context: WarningsText(warns)}
	}
	return pre(top, session, in.Command, s, rules, store, env)
}

func pre(top, session, command string, s Settings, rules []engine.MatchedRule, store *Store, env Env) Decision {
	m := NewSkillMap(s, rules)
	if m == nil {
		store.Log(map[string]any{"top": top, "skipped": "no skill map for this repository"})
		return allow()
	}
	ch, err := PushChange(top, store)
	if err != nil {
		return denyf("Commit judge: cannot judge this push: %v.", err)
	}
	if why := PushTarget(command, ch.Branch); why != "" {
		return deny(why)
	}
	if ch.UpToDate {
		return allow()
	}
	judged := store.Judged(top, ch.Branch)
	if ch.SinceJudged && ch.Base == ch.Head {
		if judged != nil && len(judged.OpenViolations) > 0 {
			return deny(RefusalMessage(judged.OpenViolations))
		}
		return allow()
	}
	port, err := PortOf(top, ch, store)
	if err != nil {
		return denyf("Commit judge: %v.", err)
	}
	refusedOpen := judged != nil && len(judged.OpenViolations) > 0
	if !refusedOpen && editsOfExistingPlans(top, ch.Base, ch.Files, m) {
		return allow()
	}
	files := PushFiles(top, m, ch.Base, ch.Head, ch.Files)
	if len(files) == 0 {
		return allow()
	}
	var ported *Ported
	if port != nil && !refusedOpen {
		paths := filePaths(files)
		same := PortIdentical(top, ch.Base, ch.Head, port, paths)
		if len(same) == len(files) {
			if err := store.RememberJudged(top, ch.Branch, ch.Head, nil); err != nil {
				return denyf("Commit judge: %v.", err)
			}
			store.Log(map[string]any{"top": top, "skipped": "port of " + port.Label + ", identical"})
			return allow()
		}
		if len(same) > 0 {
			ported = &Ported{Files: same, Source: port.Label}
			var rest []File
			for _, f := range files {
				if !contains(same, f.Path) {
					rest = append(rest, f)
				}
			}
			files = rest
		}
	}
	p, err := PlanPush(top, ch.Base, ch.Head, files, m, s, AverageCosts(s.LogFile()))
	if err != nil {
		return denyf("Commit judge: %v; run the same command again.", err)
	}
	if p.TooBig != "" {
		return denyf("Commit judge: %s's change is %d KB, more than one judge can read well (%d KB): split that file.", p.TooBig, p.TooBigSize/1024, s.MaxDiffBytes/1000)
	}
	return startOrAnswer(top, session, ch, files, p, ported, s, store, env)
}

func filePaths(files []File) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

// editsOfExistingPlans is true when every path is a plan already in base: an
// edit of a plan (a step marked done, an amendment), not new work.
func editsOfExistingPlans(top, base string, paths []string, m *SkillMap) bool {
	if len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if !m.IsPlan(p) {
			return false
		}
		if _, ok := git(top, "cat-file", "-e", base+":"+p); !ok {
			return false
		}
	}
	return true
}

// PushFiles returns the files of a push of base..head with the skills each
// falls under; files gone at head or under no skill are left out. A plan's
// code skills come only from the paths named in the lines the push changes in
// it, never from the rest of the plan: a push touching a large plan would
// otherwise pull in every skill.
func PushFiles(top string, m *SkillMap, base, head string, paths []string) []File {
	var out []File
	for _, p := range paths {
		if _, ok := git(top, "cat-file", "-e", head+":"+p); !ok {
			continue
		}
		text := ""
		if m.IsPlan(p) {
			diff, _ := git(top, "diff", base, head, "--", p)
			text = PlanChangedText(diff)
		}
		if skills := m.SkillsOf(p, text); len(skills) > 0 {
			out = append(out, File{Path: p, Skills: skills})
		}
	}
	return out
}

// PlanChangedText is the text of a file diff's added and removed lines, each
// without its +/- mark; the file headers are left out.
func PlanChangedText(fileDiff string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(fileDiff, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ") {
			continue
		}
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			out = append(out, line[1:])
		}
	}
	return strings.Join(out, "\n")
}

// PushPlan is the checkers a push plans, with what they cost.
type PushPlan struct {
	Diff       string
	ByFile     map[string]string
	Skills     []string
	Split      map[string]SkillSplit
	SkillText  []string
	Checkers   []Checker
	Naive      int
	EstUSD     float64
	Costs      Costs
	TooBig     string
	TooBigSize int
}

// PlanPush plans the fewest checkers of a push of base..head over files.
func PlanPush(top, base, head string, files []File, m *SkillMap, s Settings, costs Costs) (*PushPlan, error) {
	paths := filePaths(files)
	diff, ok := git(top, append([]string{"diff", base, head, "--"}, paths...)...)
	if !ok {
		return nil, fmt.Errorf("git could not diff %s..%s", base, head)
	}
	p := &PushPlan{Diff: diff, ByFile: DiffByFile(diff), Costs: costs, Split: map[string]SkillSplit{}}
	sizeOf := func(path string) int { return len(p.ByFile[path]) }
	groups, tooBig := GroupsOf(paths, sizeOf, s.MaxDiffBytes)
	if tooBig != "" {
		p.TooBig, p.TooBigSize = tooBig, sizeOf(tooBig)
		return p, nil
	}
	var all []string
	for _, f := range files {
		all = append(all, f.Skills...)
	}
	p.Skills = uniqueSorted(all)
	for _, sk := range p.Skills {
		f := SkillFile(sk, s.SkillDirs)
		if f == "" {
			p.SkillText = append(p.SkillText, sk)
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("reading skill %s: %w", sk, err)
		}
		p.SkillText = append(p.SkillText, string(data))
		p.Split[sk] = AspectsOf(sk, string(data))
	}
	fileGroups := make([][]File, len(groups))
	for i, g := range groups {
		for _, f := range files {
			if contains(g, f.Path) {
				fileGroups[i] = append(fileGroups[i], f)
			}
		}
	}
	planSkills := map[string]bool{}
	for _, sk := range s.PlanSkills {
		planSkills[sk] = true
	}
	p.Checkers, p.Naive = BuildCheckers(CheckerInput{
		Groups: fileGroups, Split: p.Split, IsPlan: m.IsPlan, PlanSkills: planSkills, MergeUnder: s.MergeUnderLines,
		LinesOf: func(path string) int { l, _ := ChangedLines(p.ByFile[path]); return len(l) },
	})
	for i := range p.Checkers {
		for _, f := range p.Checkers[i].Files {
			if m.IsPlan(f.Path) {
				p.Checkers[i].Plans = append(p.Checkers[i].Plans, filepath.ToSlash(filepath.Join(top, f.Path)))
			}
		}
	}
	p.EstUSD = EstimateUSD(p.Checkers, costs)
	return p, nil
}

func startOrAnswer(top, session string, ch *Change, files []File, p *PushPlan, ported *Ported, s Settings, store *Store, env Env) Decision {
	refusal := store.Refusal(session, top)
	last := store.LastVerdict(session, top)
	contentKey := VerdictKey(top, p.Diff, files, p.SkillText, nil)
	key := contentKey
	switch {
	case last != nil && last.ContentKey == contentKey:
		key = last.VerdictKey
	case refusal != nil:
		key = VerdictKey(top, p.Diff, files, p.SkillText, refusal.Violations)
	}
	verdictFile := store.path("verdict-" + key + ".json")
	lockFile := store.path("lock-" + key)
	var stored Verdict
	if store.readJSON("verdict-"+key+".json", &stored) {
		if stored.Verdict == "pass" || stored.Verdict == "fail" {
			blocks, warns := Decide(&stored)
			if err := store.Settle(session, top, ch.Branch, ch.Head, blocks, contentKey, key); err != nil {
				return denyf("Commit judge: %v.", err)
			}
			if len(blocks) > 0 {
				return deny(RefusalMessage(blocks))
			}
			if len(warns) > 0 {
				if err := store.KeepWarnings(session, top, warns); err != nil {
					store.Log(map[string]any{"top": top, "error": "keeping warnings: " + err.Error()})
				}
			}
			return allow()
		}
		os.Remove(verdictFile)
		msg := stored.Message
		if msg == "" {
			msg = "unknown"
		}
		return denyf("Commit judge: the judge gave no readable verdict (%s; see %s). Run the same command again to judge it again.", msg, s.LogFile())
	}
	if info, err := os.Stat(lockFile); err == nil && time.Since(info.ModTime()) < s.Timeout {
		return denyf("Commit judge: still checking this push against the skills (started %d s ago). Run the same command again in a minute.", int(time.Since(info.ModTime()).Seconds()))
	}
	planLog := map[string]any{"top": top, "session": session, "files": len(files), "naive": p.Naive, "planned": len(p.Checkers), "by_skill": CheckersBySkill(p.Checkers), "est_usd": p.EstUSD}
	if why := BudgetRefusal(p.Checkers, p.EstUSD, files, s.MaxCheckers, s.MaxUSD); why != "" {
		planLog["refused"] = "over budget: a task too big for one push"
		store.Log(planLog)
		return deny(why)
	}
	job, err := writeJob(top, session, key, ch.Head, files, p, ported, s, store)
	if err != nil {
		return denyf("Commit judge: %v; run the same command again.", err)
	}
	job.VerdictFile, job.LockFile = verdictFile, lockFile
	jobFile := store.path("job-" + key + ".json")
	data, err := json.Marshal(job)
	if err == nil {
		err = os.WriteFile(jobFile, data, 0o644)
	}
	if err != nil {
		return denyf("Commit judge: writing the job: %v; run the same command again.", err)
	}
	if err := takeLock(lockFile, s.Timeout); err != nil {
		return deny("Commit judge: still checking this push against the skills. Run the same command again in a minute.")
	}
	if err := env.Start(jobFile); err != nil {
		os.Remove(lockFile)
		return denyf("Commit judge: could not start the judge: %v.", err)
	}
	planLog["started"] = len(p.Checkers)
	store.Log(planLog)
	what := "the branch adds"
	if ch.SinceJudged {
		what = "changed since the last judged push"
	}
	return denyf("Commit judge: started checking this push (%d files %s, %d checkers and a parent judge) against the skills; it takes a few minutes. Run the same command again: it then passes, or lists what to fix.", len(files), what, len(p.Checkers))
}

// takeLock creates the lock file; a lock older than timeout is a dead one,
// taken over.
func takeLock(lockFile string, timeout time.Duration) error {
	if info, err := os.Stat(lockFile); err == nil && time.Since(info.ModTime()) >= timeout {
		os.Remove(lockFile)
	}
	f, err := os.OpenFile(lockFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprint(time.Now().UnixMilli()))
	return err
}

// writeJob writes each checker's diff (and delta, on a follow-up) and returns
// the job.
func writeJob(top, session, key, head string, files []File, p *PushPlan, ported *Ported, s Settings, store *Store) (*Job, error) {
	if err := ensureDir(s.StateDir); err != nil {
		return nil, fmt.Errorf("creating judge state dir: %w", err)
	}
	diffFiles := map[string]string{}
	for i := range p.Checkers {
		c := &p.Checkers[i]
		id := pathsKey(c.Files)
		if _, ok := diffFiles[id]; !ok {
			f := store.path(fmt.Sprintf("change-%s-%d.patch", key, len(diffFiles)))
			if err := os.WriteFile(f, []byte(CheckerDiff(c.Files, p.ByFile)), 0o644); err != nil {
				return nil, err
			}
			diffFiles[id] = f
		}
		c.DiffFile = diffFiles[id]
	}
	whole := store.path("change-" + key + ".patch")
	if err := os.WriteFile(whole, []byte(p.Diff), 0o644); err != nil {
		return nil, err
	}
	claudeMd := ""
	if data, err := os.ReadFile(filepath.Join(top, "CLAUDE.md")); err == nil {
		claudeMd = string(data)
	}
	var principles []Principle
	for _, sk := range p.Skills {
		if t := p.Split[sk].Principles; t != "" {
			principles = append(principles, Principle{Skill: sk, Text: t})
		}
	}
	fu, deltaErr := store.PlanFollowUp(session, top, filePaths(files), key, head)
	if fu != nil {
		data, err := os.ReadFile(fu.DeltaFile)
		if err != nil {
			return nil, err
		}
		deltaBy := DiffByFile(string(data))
		deltas := map[string]string{}
		for i := range p.Checkers {
			c := &p.Checkers[i]
			if _, ok := deltas[c.DiffFile]; !ok {
				f := store.path(fmt.Sprintf("checker-delta-%s-%d.patch", key, len(deltas)))
				if err := os.WriteFile(f, []byte(CheckerDiff(c.Files, deltaBy)), 0o644); err != nil {
					return nil, err
				}
				deltas[c.DiffFile] = f
			}
			c.DeltaFile = deltas[c.DiffFile]
		}
	}
	readDirs := append(append([]string{}, s.SkillDirs...), s.StateDir)
	return &Job{
		Top: top, Session: session, Checkers: p.Checkers, FollowUp: fu, DeltaError: deltaErr,
		Parent: ParentInput{
			Policy: s.SeverityPolicy, Top: top, Principles: principles, ClaudeMd: claudeMd, Files: files,
			DiffFile: whole, Ported: ported, RequirePlan: s.RequirePlan, PlanDirs: s.PlanPaths,
		},
		ReadDirs: readDirs, EstUSD: p.EstUSD, CheckerUSD: p.Costs.Checker, ParentUSD: p.Costs.Parent,
		Concurrency: s.Concurrency, Checker: s.CheckerModel, ParentModel: s.ParentModel,
		TimeoutSecs: int(s.Timeout.Seconds()), Bin: s.ClaudeBin,
	}, nil
}

// ErrNotRepo is returned by DryRun outside a git checkout.
var ErrNotRepo = errors.New("not a git checkout")

// DryRunReport is what a push of base..head would plan.
type DryRunReport struct {
	Files    []string       `json:"files"`
	Naive    int            `json:"naive"`
	Checkers int            `json:"checkers"`
	BySkill  map[string]int `json:"by_skill"`
	EstUSD   float64        `json:"est_usd"`
	Refused  bool           `json:"refused"`
	TooBig   string         `json:"too_big,omitempty"`
}

// DryRun plans a push of base..head of the checkout at dir, starting nothing.
func DryRun(dir, base, head string, load func(top string) (Settings, []engine.MatchedRule, error)) (*DryRunReport, error) {
	top := gitLine(dir, "rev-parse", "--show-toplevel")
	if top == "" {
		return nil, ErrNotRepo
	}
	s, rules, err := load(top)
	if err != nil {
		return nil, err
	}
	m := NewSkillMap(s, rules)
	if m == nil {
		return nil, errors.New("no skill map for this repository")
	}
	out, _ := git(top, "diff", "--name-only", base, head)
	files := PushFiles(top, m, base, head, lines(out))
	p, err := PlanPush(top, base, head, files, m, s, AverageCosts(s.LogFile()))
	if err != nil {
		return nil, err
	}
	r := &DryRunReport{Naive: p.Naive, Checkers: len(p.Checkers), BySkill: CheckersBySkill(p.Checkers), EstUSD: p.EstUSD, TooBig: p.TooBig}
	for _, f := range files {
		r.Files = append(r.Files, f.Path+": "+strings.Join(f.Skills, ", "))
	}
	r.Refused = p.TooBig == "" && BudgetRefusal(p.Checkers, p.EstUSD, files, s.MaxCheckers, s.MaxUSD) != ""
	return r, nil
}
