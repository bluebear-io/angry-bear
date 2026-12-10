package judge

import (
	"regexp"
	"strconv"
	"strings"
)

// How a patch changes a file.
const (
	ChangeModified = "modified"
	ChangeAdded    = "added"
	ChangeDeleted  = "deleted"
	ChangeRenamed  = "renamed"
)

// Kinds of a patch line.
const (
	LineContext = "context"
	LineAdded   = "added"
	LineRemoved = "removed"
)

// PatchLine is one line of a hunk. Old and New are its numbers in the old
// and the new file, 0 where it has none.
type PatchLine struct {
	Kind string `json:"kind"`
	Old  int    `json:"old,omitempty"`
	New  int    `json:"new,omitempty"`
	Text string `json:"text"`
}

// PatchHunk is one hunk of a file's patch.
type PatchHunk struct {
	Header string      `json:"header"`
	Lines  []PatchLine `json:"lines"`
}

// PatchFile is one file of a patch. OldPath is set for a rename.
type PatchFile struct {
	Path    string      `json:"path"`
	OldPath string      `json:"old_path,omitempty"`
	Change  string      `json:"change"`
	Hunks   []PatchHunk `json:"hunks,omitempty"`
}

var (
	// numberRe is the prefix NumberedDiff puts on each hunk line.
	numberRe   = regexp.MustCompile(`^[ \d]{6} \| `)
	hunkFullRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
)

// ParsePatch reads a patch NumberedDiff wrote into its files, hunks and
// lines. Like NumberedDiff, a hunk ends when its header's counts are used
// up, so a removed "--" or an added "++" line is never a file header.
func ParsePatch(numbered string) []PatchFile {
	var files []PatchFile
	text := strings.ReplaceAll(numbered, "\r\n", "\n")
	idx := diffStartRe.FindAllStringIndex(text, -1)
	for i, loc := range idx {
		end := len(text)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		files = append(files, parseFilePatch(text[loc[0]:end]))
	}
	return files
}

func parseFilePatch(part string) PatchFile {
	f := PatchFile{Change: ChangeModified}
	if m := diffHeaderRe.FindStringSubmatch(part); m != nil {
		f.Path = m[2]
	}
	var hunk *PatchHunk
	oldLeft, newLeft, oldNext, newNext := 0, 0, 0, 0
	for _, line := range strings.Split(part, "\n") {
		if oldLeft == 0 && newLeft == 0 {
			if hunk != nil {
				f.Hunks = append(f.Hunks, *hunk)
				hunk = nil
			}
			readFileHeader(&f, line)
			m := hunkFullRe.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			oldLeft, newLeft = hunkCount(m[2]), hunkCount(m[4])
			oldNext, _ = strconv.Atoi(m[1])
			newNext, _ = strconv.Atoi(m[3])
			hunk = &PatchHunk{Header: line}
			continue
		}
		if strings.HasPrefix(line, "\\") {
			continue
		}
		body := numberRe.ReplaceAllString(line, "")
		switch {
		case strings.HasPrefix(body, "-"):
			hunk.Lines = append(hunk.Lines, PatchLine{Kind: LineRemoved, Old: oldNext, Text: body[1:]})
			oldNext++
			oldLeft--
		case strings.HasPrefix(body, "+"):
			hunk.Lines = append(hunk.Lines, PatchLine{Kind: LineAdded, New: newNext, Text: body[1:]})
			newNext++
			newLeft--
		default:
			hunk.Lines = append(hunk.Lines, PatchLine{Kind: LineContext, Old: oldNext, New: newNext, Text: strings.TrimPrefix(body, " ")})
			oldNext++
			newNext++
			oldLeft--
			newLeft--
		}
	}
	if hunk != nil {
		f.Hunks = append(f.Hunks, *hunk)
	}
	return f
}

func readFileHeader(f *PatchFile, line string) {
	switch {
	case strings.HasPrefix(line, "new file mode"):
		f.Change = ChangeAdded
	case strings.HasPrefix(line, "deleted file mode"):
		f.Change = ChangeDeleted
	case strings.HasPrefix(line, "rename from "):
		f.Change = ChangeRenamed
		f.OldPath = strings.TrimPrefix(line, "rename from ")
	case strings.HasPrefix(line, "rename to "):
		f.Path = strings.TrimPrefix(line, "rename to ")
	}
}
