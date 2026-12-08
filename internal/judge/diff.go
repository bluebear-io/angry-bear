package judge

import (
	"regexp"
	"sort"
	"strings"
)

var (
	diffHeaderRe = regexp.MustCompile(`(?m)^diff --git a/(.+?) b/(.+)$`)
	diffStartRe  = regexp.MustCompile(`(?m)^diff --git `)
)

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
