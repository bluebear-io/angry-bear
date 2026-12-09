package judge

import (
	"reflect"
	"testing"
)

const multiHunkDiff = `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,3 @@
 package main
-import "fmt"
+import "os"

@@ -10,2 +10,3 @@ func main() {
 	run()
+	os.Exit(0)
 }
`

const addedDiff = `diff --git a/new.go b/new.go
new file mode 100644
index 0000000..3333333
--- /dev/null
+++ b/new.go
@@ -0,0 +1,2 @@
+package main
+// --flag is parsed in cli.go
`

const deletedDiff = `diff --git a/old.go b/old.go
deleted file mode 100644
index 4444444..0000000
--- a/old.go
+++ /dev/null
@@ -1,2 +0,0 @@
-package main
--- a dashed comment line
\ No newline at end of file
`

const renamedDiff = `diff --git a/a/before.go b/a/after.go
similarity index 90%
rename from a/before.go
rename to a/after.go
index 5555555..6666666 100644
--- a/a/before.go
+++ b/a/after.go
@@ -4,1 +4,1 @@
-var x = 1
+var x = 2
`

func TestParsePatch(t *testing.T) {
	cases := []struct {
		name string
		diff string
		want []PatchFile
	}{
		{
			name: "modified file with two hunks",
			diff: multiHunkDiff,
			want: []PatchFile{{Path: "main.go", Change: ChangeModified, Hunks: []PatchHunk{
				{Header: "@@ -1,3 +1,3 @@", Lines: []PatchLine{
					{Kind: LineContext, Old: 1, New: 1, Text: "package main"},
					{Kind: LineRemoved, Old: 2, Text: `import "fmt"`},
					{Kind: LineAdded, New: 2, Text: `import "os"`},
					{Kind: LineContext, Old: 3, New: 3, Text: ""},
				}},
				{Header: "@@ -10,2 +10,3 @@ func main() {", Lines: []PatchLine{
					{Kind: LineContext, Old: 10, New: 10, Text: "\trun()"},
					{Kind: LineAdded, New: 11, Text: "\tos.Exit(0)"},
					{Kind: LineContext, Old: 11, New: 12, Text: "}"},
				}},
			}}},
		},
		{
			name: "added file whose line starts with dashes",
			diff: addedDiff,
			want: []PatchFile{{Path: "new.go", Change: ChangeAdded, Hunks: []PatchHunk{
				{Header: "@@ -0,0 +1,2 @@", Lines: []PatchLine{
					{Kind: LineAdded, New: 1, Text: "package main"},
					{Kind: LineAdded, New: 2, Text: "// --flag is parsed in cli.go"},
				}},
			}}},
		},
		{
			name: "deleted file with a removed line that looks like a file header",
			diff: deletedDiff,
			want: []PatchFile{{Path: "old.go", Change: ChangeDeleted, Hunks: []PatchHunk{
				{Header: "@@ -1,2 +0,0 @@", Lines: []PatchLine{
					{Kind: LineRemoved, Old: 1, Text: "package main"},
					{Kind: LineRemoved, Old: 2, Text: "-- a dashed comment line"},
				}},
			}}},
		},
		{
			name: "renamed file",
			diff: renamedDiff,
			want: []PatchFile{{Path: "a/after.go", OldPath: "a/before.go", Change: ChangeRenamed, Hunks: []PatchHunk{
				{Header: "@@ -4,1 +4,1 @@", Lines: []PatchLine{
					{Kind: LineRemoved, Old: 4, Text: "var x = 1"},
					{Kind: LineAdded, New: 4, Text: "var x = 2"},
				}},
			}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// The judge keeps the numbered patch its checker read.
			got := ParsePatch(NumberedDiff(c.diff))
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}

func TestParsePatchKeepsFileOrder(t *testing.T) {
	got := ParsePatch(NumberedDiff(addedDiff + renamedDiff))
	if len(got) != 2 || got[0].Path != "new.go" || got[1].Path != "a/after.go" {
		t.Fatalf("got files %+v, want new.go then a/after.go", got)
	}
}
