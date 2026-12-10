package judge

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	diffHeaderRe = regexp.MustCompile(`(?m)^diff --git a/(.+?) b/(.+)$`)
	diffStartRe  = regexp.MustCompile(`(?m)^diff --git `)
	hunkRe       = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
)

// NumberedDiff prefixes each hunk line of a unified diff with its line number
// in the new file ("  12 | +code"; a removed line gets a blank number), so a
// model reports file lines, not positions in the diff. A hunk ends when its
// header's counts are used up, so a removed line starting "--" or an added
// one starting "++" is never taken for a file header.
func NumberedDiff(diff string) string {
	lines := strings.Split(diff, "\n")
	out := make([]string, 0, len(lines))
	oldLeft, newLeft, next := 0, 0, 0
	for _, line := range lines {
		if oldLeft == 0 && newLeft == 0 {
			if m := hunkRe.FindStringSubmatch(line); m != nil {
				oldLeft, newLeft = hunkCount(m[1]), hunkCount(m[3])
				next, _ = strconv.Atoi(m[2])
			}
			out = append(out, line)
			continue
		}
		switch {
		case strings.HasPrefix(line, "-"):
			oldLeft--
			out = append(out, "       | "+line)
		case strings.HasPrefix(line, "+"):
			newLeft--
			out = append(out, fmt.Sprintf("%6d | %s", next, line))
			next++
		case strings.HasPrefix(line, "\\"):
			out = append(out, line)
		default:
			oldLeft--
			newLeft--
			out = append(out, fmt.Sprintf("%6d | %s", next, line))
			next++
		}
	}
	return strings.Join(out, "\n")
}

// hunkCount is a hunk header's line count, which git omits when it is 1.
func hunkCount(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

// DiffByFile splits a unified git diff by file: path -> its part.
func DiffByFile(diff string) map[string]string {
	parts := map[string]string{}
	idx := diffStartRe.FindAllStringIndex(diff, -1)
	for i, loc := range idx {
		end := len(diff)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		part := diff[loc[0]:end]
		if m := diffHeaderRe.FindStringSubmatch(part); m != nil {
			parts[strings.TrimRight(m[2], "\r")] = part
		}
	}
	return parts
}

// ChangedLines returns a file's diff part as its added and removed lines, in
// order, each trimmed at its end. ok is false for a part with no hunk (a
// binary file, a mode change or a rename alone).
func ChangedLines(part string) (out []string, ok bool) {
	inHunk := false
	for _, line := range strings.Split(strings.ReplaceAll(part, "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "@@"):
			inHunk = true
		case inHunk && (strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-")):
			out = append(out, strings.TrimRight(line, " \t"))
		}
	}
	return out, inHunk
}

// GroupsOf packs files into groups whose summed sizes are each at most limit,
// every file whole. tooBig names a file over the limit alone.
func GroupsOf(files []string, sizeOf func(string) int, limit int) (groups [][]string, tooBig string) {
	for _, f := range files {
		if sizeOf(f) > limit {
			return nil, f
		}
	}
	sorted := append([]string{}, files...)
	sort.SliceStable(sorted, func(i, j int) bool { return sizeOf(sorted[i]) > sizeOf(sorted[j]) })
	var sizes []int
	for _, f := range sorted {
		placed := false
		for i := range groups {
			if sizes[i]+sizeOf(f) <= limit {
				groups[i] = append(groups[i], f)
				sizes[i] += sizeOf(f)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []string{f})
			sizes = append(sizes, sizeOf(f))
		}
	}
	return groups, ""
}
