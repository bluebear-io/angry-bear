package judge

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// git runs git in dir and returns its stdout, or ok=false when git fails.
func git(dir string, args ...string) (string, bool) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", false
	}
	return out.String(), true
}

// gitLine is git's stdout trimmed, or "" when git fails.
func gitLine(dir string, args ...string) string {
	out, ok := git(dir, args...)
	if !ok {
		return ""
	}
	return strings.TrimSpace(out)
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// pushRe matches `git push` as its own git command, git's global options
// (-C <dir>, -c <k>=<v>, --no-pager…) allowed before it. Group 1 is the rest
// of the push command up to the next shell separator.
var pushRe = regexp.MustCompile(`(?:^|[;&|(]\s*|\s)git\s+(?:(?:-[Cc]\s+(?:"[^"]*"|'[^']*'|\S+)|--?[\w-]+(?:=(?:"[^"]*"|'[^']*'|\S+))?)\s+)*push\b([^;&|]*)`)

var skipPushRe = regexp.MustCompile(`(?:^|\s)(?:--delete|-d|--tags)(?:\s|$)`)

// IsPush reports whether command runs a `git push` the judge judges: not
// `git stash push`, not a delete, not a push of tags alone.
func IsPush(command string) bool {
	m := pushRe.FindStringSubmatch(command)
	if m == nil {
		return false
	}
	return !skipPushRe.MatchString(m[1])
}

// PushTarget returns "" when the push in command sends only the checked-out
// branch, else the refusal in words.
func PushTarget(command, branch string) string {
	m := pushRe.FindStringSubmatch(command)
	if m == nil {
		return ""
	}
	var words []string
	for _, w := range strings.Fields(m[1]) {
		if !strings.HasPrefix(w, "-") {
			words = append(words, w)
		}
	}
	if len(words) < 2 {
		return ""
	}
	own := map[string]bool{
		branch: true, "HEAD": true, "HEAD:" + branch: true, branch + ":" + branch: true,
		"refs/heads/" + branch: true, "HEAD:refs/heads/" + branch: true,
	}
	var other []string
	for _, r := range words[1:] {
		if !own[strings.TrimPrefix(r, "+")] {
			other = append(other, r)
		}
	}
	if len(other) == 0 {
		return ""
	}
	return fmt.Sprintf("Commit judge: the judge judges a push of the checked-out branch (%s), and this push names %s: check it out first, then push it.", branch, strings.Join(other, ", "))
}

var (
	wordPat = `("([^"]+)"|'([^']+)'|([^\s;&|]+))`
	gitCRe  = regexp.MustCompile(`\bgit\s+-C\s+` + wordPat)
	cdRe    = regexp.MustCompile(`(?:^|[;&|]\s*)cd\s+` + wordPat)
)

// CommandDir is the directory command runs git in: its `git -C <dir>`, else
// its `cd <dir>`, else cwd. A relative directory is taken from cwd.
func CommandDir(command, cwd string) string {
	pick := func(m []string) string {
		if m == nil {
			return ""
		}
		for _, g := range m[2:5] {
			if g != "" {
				return g
			}
		}
		return ""
	}
	dir := pick(gitCRe.FindStringSubmatch(command))
	if dir == "" {
		dir = pick(cdRe.FindStringSubmatch(command))
	}
	if dir == "" {
		return cwd
	}
	if !filepath.IsAbs(dir) && cwd != "" {
		dir = filepath.Join(cwd, dir)
	}
	return dir
}

// defaultRefs are the refs a branch is compared to, in order.
var defaultRefs = []string{"origin/HEAD", "origin/main", "origin/master"}

// Change is what a push of the checked-out branch adds for the judge.
type Change struct {
	Branch   string
	Base     string
	Head     string
	Files    []string
	UpToDate bool
	// SinceJudged: Base is the HEAD last judged on the branch (else the merge
	// base with the default branch).
	SinceJudged bool
}

// PushChange returns what a push of top's checked-out branch adds: the
// commits since the HEAD last judged on the branch when the branch still holds
// it, else the branch against its merge base with the default branch.
func PushChange(top string, store *Store) (*Change, error) {
	branch := gitLine(top, "symbolic-ref", "--short", "HEAD")
	if branch == "" {
		return nil, fmt.Errorf("no branch is checked out (a detached HEAD)")
	}
	head := gitLine(top, "rev-parse", "HEAD")
	remote := gitLine(top, "rev-parse", "-q", "--verify", "refs/remotes/origin/"+branch)
	ref := ""
	for _, r := range defaultRefs {
		if _, ok := git(top, "rev-parse", "-q", "--verify", r); ok {
			ref = r
			break
		}
	}
	if ref == "" {
		return nil, fmt.Errorf("none of %s is known here, so what the branch adds cannot be told (git fetch origin first)", strings.Join(defaultRefs, ", "))
	}
	mergeBase := gitLine(top, "merge-base", "HEAD", ref)
	if mergeBase == "" {
		return nil, fmt.Errorf("the branch has no merge base with %s", ref)
	}
	base, since := mergeBase, false
	if judged := store.Judged(top, branch); judged != nil {
		if _, ok := git(top, "merge-base", "--is-ancestor", judged.Head, head); ok {
			base, since = judged.Head, true
		}
	}
	out, _ := git(top, "diff", "--name-only", base, head)
	return &Change{Branch: branch, Base: base, Head: head, Files: lines(out), UpToDate: remote == head, SinceJudged: since}, nil
}
