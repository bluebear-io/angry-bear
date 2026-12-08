package judge

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// A change that already passed the judge in one checkout, copied unchanged
// into another, is not judged again. Its commit names the change it copies:
//
//	Port-of: <source checkout> <base sha>..<head sha>

var (
	portRe      = regexp.MustCompile(`(?m)^Port-of:[ \t]+(.+?)[ \t]+([0-9a-fA-F]{7,40})\.\.([0-9a-fA-F]{7,40})[ \t]*\r?$`)
	portNamedRe = regexp.MustCompile(`(?mi)^Port-of:`)
)

// PortTrailer is one Port-of trailer.
type PortTrailer struct{ Path, Base, Head string }

// PortTrailers returns the Port-of trailers of the commits base..head of top.
func PortTrailers(top, base, head string) ([]PortTrailer, error) {
	msgs, ok := git(top, "log", "--format=%B", base+".."+head)
	if !ok {
		return nil, fmt.Errorf("git could not read the commit messages of %s..%s", base, head)
	}
	var out []PortTrailer
	for _, m := range portRe.FindAllStringSubmatch(msgs, -1) {
		out = append(out, PortTrailer{Path: m[1], Base: m[2], Head: m[3]})
	}
	if len(portNamedRe.FindAllString(msgs, -1)) > len(out) {
		return nil, fmt.Errorf("a Port-of trailer is not `Port-of: <source checkout> <base sha>..<head sha>`")
	}
	return out, nil
}

// PortSource is a verified port source.
type PortSource struct{ Top, Base, Head, Label string }

// PortOf returns the source a push's Port-of trailer names, checked to have
// passed the judge: merged into its origin/main or origin/master, or recorded
// as passed in the store. It returns nil, nil when there is no trailer.
func PortOf(top string, ch *Change, store *Store) (*PortSource, error) {
	trailers, err := PortTrailers(top, ch.Base, ch.Head)
	if err != nil {
		return nil, err
	}
	if len(trailers) == 0 {
		return nil, nil
	}
	if len(trailers) > 1 {
		return nil, fmt.Errorf("this push names more than one Port-of source (%d); a port copies one judged change: push each port on its own", len(trailers))
	}
	t := trailers[0]
	label := fmt.Sprintf("%s %s..%s", t.Path, t.Base, t.Head)
	if _, err := os.Stat(t.Path); err != nil {
		return nil, fmt.Errorf("the Port-of source checkout %s does not exist here", t.Path)
	}
	srcTop := gitLine(t.Path, "rev-parse", "--show-toplevel")
	if srcTop == "" {
		return nil, fmt.Errorf("the Port-of source %s is not a git checkout", t.Path)
	}
	base := gitLine(srcTop, "rev-parse", "-q", "--verify", t.Base+"^{commit}")
	head := gitLine(srcTop, "rev-parse", "-q", "--verify", t.Head+"^{commit}")
	if base == "" || head == "" {
		return nil, fmt.Errorf("the Port-of range %s..%s cannot be read in %s (git fetch there first)", t.Base, t.Head, srcTop)
	}
	merged := false
	for _, r := range []string{"origin/main", "origin/master"} {
		if _, ok := git(srcTop, "rev-parse", "-q", "--verify", r); !ok {
			continue
		}
		if _, ok := git(srcTop, "merge-base", "--is-ancestor", head, r); ok {
			merged = true
		}
	}
	if !merged && !store.JudgedPass(srcTop, head) {
		return nil, fmt.Errorf("the Port-of source %s has not passed the judge: it is not merged into origin/main or origin/master and the judge records no passed push of it. Port a merged change", label)
	}
	return &PortSource{Top: srcTop, Base: base, Head: head, Label: label}, nil
}

// RenameProject replaces the whole word from with to in line.
func RenameProject(line, from, to string) string {
	if from == "" || to == "" || from == to {
		return line
	}
	return regexp.MustCompile(`\b`+regexp.QuoteMeta(from)+`\b`).ReplaceAllString(line, to)
}

// projectName is the root package.json name of top at rev, or "".
func projectName(top, rev string) string {
	out, ok := git(top, "show", rev+":package.json")
	if !ok {
		return ""
	}
	var pkg struct {
		Name string `json:"name"`
	}
	if json.Unmarshal([]byte(out), &pkg) != nil {
		return ""
	}
	return pkg.Name
}

// PortIdentical returns which of paths the port (base..head of top) changes
// exactly as src did, its project name made this one's: the same added and
// removed lines, in order.
func PortIdentical(top, base, head string, src *PortSource, paths []string) []string {
	flags := []string{"diff", "--no-color", "--no-ext-diff"}
	portDiff, ok1 := git(top, append(append(flags, base, head, "--"), paths...)...)
	srcDiff, ok2 := git(src.Top, append(flags, src.Base, src.Head)...)
	if !ok1 || !ok2 {
		return nil
	}
	from, to := projectName(src.Top, src.Head), projectName(top, head)
	portBy, srcBy := DiffByFile(portDiff), DiffByFile(srcDiff)
	var same []string
	for _, p := range paths {
		mine, ok := ChangedLines(portBy[p])
		if !ok {
			continue
		}
		part, has := srcBy[p]
		if !has {
			continue
		}
		theirs, ok := ChangedLines(part)
		if !ok || len(mine) != len(theirs) {
			continue
		}
		equal := true
		for i := range mine {
			if mine[i] != RenameProject(theirs[i], from, to) {
				equal = false
				break
			}
		}
		if equal {
			same = append(same, p)
		}
	}
	return same
}
