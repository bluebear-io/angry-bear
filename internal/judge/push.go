package judge

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

// pushRe matches `git push` as its own git command, git called by name or by
// path (/usr/bin/git, git.exe), git's global options (-C <dir>, -c <k>=<v>,
// --no-pager…) allowed before it. Group 1 is the rest of the push command up
// to the next shell separator.
var pushRe = regexp.MustCompile(`(?:^|[;&|(]\s*|\s)(?:"[^"]*[/\\]|'[^']*[/\\]|[^\s;&|()"']*[/\\])?git(?:\.exe)?["']?\s+(?:(?:-[Cc]\s+(?:"[^"]*"|'[^']*'|\S+)|--?[\w-]+(?:=(?:"[^"]*"|'[^']*'|\S+))?)\s+)*push\b([^;&|]*)`)

// valueOpts are the push options whose value is the next word.
var valueOpts = map[string]bool{
	"-o": true, "--push-option": true, "--repo": true, "--receive-pack": true, "--exec": true,
}

// OverrideOption is the push option (`git push -o angry-bear-override`) that
// lets a push through the judge.
const OverrideOption = "angry-bear-override"

// pushArgs is what a push command names: its remote and refspecs, its flags
// (each without its value) and its push options' values.
type pushArgs struct {
	refspecs    []string
	flags       map[string]bool
	pushOptions []string
}

func parsePush(rest string) pushArgs {
	return parsePushWords(strings.Fields(rest))
}

func parsePushWords(fields []string) pushArgs {
	a := pushArgs{flags: map[string]bool{}}
	var words []string
	repo := false
	for i := 0; i < len(fields); i++ {
		w := fields[i]
		if !strings.HasPrefix(w, "-") || w == "-" {
			words = append(words, w)
			continue
		}
		name := w
		k := strings.Index(w, "=")
		if k > 0 {
			name = w[:k]
		}
		if strings.HasPrefix(w, "-o") && len(w) > 2 {
			name = "-o"
			a.pushOptions = append(a.pushOptions, w[2:])
		}
		if name == "--push-option" && k > 0 {
			a.pushOptions = append(a.pushOptions, w[k+1:])
		}
		a.flags[name] = true
		if name == "--repo" {
			repo = true
		}
		if valueOpts[w] {
			if (w == "-o" || w == "--push-option") && i+1 < len(fields) {
				a.pushOptions = append(a.pushOptions, fields[i+1])
			}
			i++
		}
	}
	if !repo && len(words) > 0 {
		words = words[1:]
	}
	a.refspecs = words
	return a
}

// shellCommands splits command into its simple commands, each as its words
// with quotes and escapes removed: a separator or a word break inside quotes
// is text.
func shellCommands(command string) [][]string {
	var cmds [][]string
	var words []string
	var word strings.Builder
	inWord := false
	var quote rune
	escaped := false
	endWord := func() {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			cmds = append(cmds, words)
			words = nil
		}
	}
	for _, c := range command {
		switch {
		case escaped:
			word.WriteRune(c)
			inWord, escaped = true, false
		case quote != 0:
			if c == quote {
				quote = 0
			} else if c == '\\' && quote == '"' {
				escaped = true
			} else {
				word.WriteRune(c)
			}
		case c == '\'' || c == '"':
			quote, inWord = c, true
		case c == '\\':
			escaped = true
		case strings.ContainsRune(";&|()`\n", c):
			endCommand()
		case c == ' ' || c == '\t' || c == '\r':
			endWord()
		default:
			word.WriteRune(c)
			inWord = true
		}
	}
	endCommand()
	return cmds
}

// gitPushArgs returns the words after `push` when words run `git push` (git by
// name or path, its global options before push), else ok=false.
func gitPushArgs(words []string) ([]string, bool) {
	for i, w := range words {
		base := filepath.Base(strings.ReplaceAll(w, "\\", "/"))
		if base != "git" && base != "git.exe" {
			continue
		}
		j := i + 1
		for j < len(words) && strings.HasPrefix(words[j], "-") {
			if words[j] == "-C" || words[j] == "-c" {
				j++
			}
			j++
		}
		if j < len(words) && words[j] == "push" {
			return words[j+1:], true
		}
	}
	return nil, false
}

// IsPush reports whether command runs a `git push` the judge judges: not
// `git stash push`, not a delete, not a push of tags alone.
func IsPush(command string) bool {
	m := pushRe.FindStringSubmatch(command)
	if m == nil {
		return false
	}
	a := parsePush(m[1])
	if a.flags["--delete"] || a.flags["-d"] {
		return false
	}
	return !(a.flags["--tags"] && len(a.refspecs) == 0)
}

// quotedPushRe finds a git push inside one word: a quoted string that a
// shell may still run (bash -c '…', "$(…)", "`…`").
var quotedPushRe = regexp.MustCompile(`\bgit(?:\.exe)?\b[\s\S]*\bpush\b`)

// IsOverride reports whether command pushes and every push in it carries the
// override push option. A git push inside a quoted word counts as a push
// without the option, as it may run unseen.
func IsOverride(command string) bool {
	pushes := 0
	for _, words := range shellCommands(command) {
		for _, w := range words {
			if quotedPushRe.MatchString(w) {
				return false
			}
		}
		args, ok := gitPushArgs(words)
		if !ok {
			continue
		}
		pushes++
		if !slices.Contains(parsePushWords(args).pushOptions, OverrideOption) {
			return false
		}
	}
	return pushes > 0
}

// PushTarget returns "" when the push in command sends only the checked-out
// branch, else the refusal in words.
func PushTarget(command, branch string) string {
	m := pushRe.FindStringSubmatch(command)
	if m == nil {
		return ""
	}
	a := parsePush(m[1])
	for _, f := range []string{"--all", "--branches", "--mirror"} {
		if a.flags[f] {
			return fmt.Sprintf("Commit judge: %s pushes every branch, and the judge judges one: push the checked-out branch (%s) alone, then each other branch checked out.", f, branch)
		}
	}
	own := map[string]bool{
		branch: true, "HEAD": true, "HEAD:" + branch: true, branch + ":" + branch: true,
		"refs/heads/" + branch: true, "HEAD:refs/heads/" + branch: true,
	}
	var other []string
	for _, r := range a.refspecs {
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
