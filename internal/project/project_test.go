package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func gitRepoWithRemote(t *testing.T, remote string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", remote}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return dir
}

func TestRecordThenList(t *testing.T) {
	home := t.TempDir()
	rootA := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	rootB := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	t1 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	t2 := t1.Add(time.Hour)

	if err := Record(home, KeyOf(rootA), rootA, "claude", t1); err != nil {
		t.Fatalf("Record A: %v", err)
	}
	if err := Record(home, KeyOf(rootB), rootB, "cursor", t2); err != nil {
		t.Fatalf("Record B: %v", err)
	}
	if err := Record(home, KeyOf(rootB), rootB, "cursor", t2); err != nil {
		t.Fatalf("Record B again: %v", err)
	}

	got, err := List(home)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d projects, want 1: %+v", len(got), got)
	}
	p := got[0]
	if p.Key != "acme/widgets" || p.Name != "acme/widgets" {
		t.Errorf("got key %q name %q, want acme/widgets", p.Key, p.Name)
	}
	if want := []string{rootA, rootB}; !reflect.DeepEqual(p.Roots, want) {
		t.Errorf("got roots %v, want %v", p.Roots, want)
	}
	if !p.LastHook["claude"].Equal(t1) || !p.LastHook["cursor"].Equal(t2) {
		t.Errorf("got last_hook %v, want claude=%v cursor=%v", p.LastHook, t1, t2)
	}
}

func TestRecordNoRemoteUsesPath(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	if err := Record(home, KeyOf(root), root, "claude", time.Now()); err != nil {
		t.Fatalf("Record: %v", err)
	}
	got, err := List(home)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d projects, want 1", len(got))
	}
	if got[0].Key != filepath.Clean(root) {
		t.Errorf("got key %q, want %q", got[0].Key, filepath.Clean(root))
	}
	if got[0].Name != filepath.Base(root) {
		t.Errorf("got name %q, want %q", got[0].Name, filepath.Base(root))
	}
}

func TestListSkipsCorruptFile(t *testing.T) {
	home := t.TempDir()
	good := t.TempDir()
	bad := t.TempDir()
	if err := Record(home, KeyOf(good), good, "claude", time.Now()); err != nil {
		t.Fatalf("Record good: %v", err)
	}
	if err := Record(home, KeyOf(bad), bad, "claude", time.Now()); err != nil {
		t.Fatalf("Record bad: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dirOf(home, KeyOf(bad)), "project.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := List(home)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 || got[0].Key != filepath.Clean(good) {
		t.Errorf("got %+v, want only %q", got, good)
	}
}

func TestListEmptyHome(t *testing.T) {
	got, err := List(t.TempDir())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d projects, want 0", len(got))
	}
}

func TestConcurrentRecord(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	var times []time.Time
	for i := 0; i < 20; i++ {
		times = append(times, base.Add(time.Duration(i)*time.Minute))
	}
	for _, at := range times {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Record(home, KeyOf(root), root, "claude", at); err != nil {
				t.Errorf("Record: %v", err)
			}
		}()
	}
	wg.Wait()

	got, err := List(home)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d projects, want 1", len(got))
	}
	last := got[0].LastHook["claude"]
	found := false
	for _, at := range times {
		if at.Equal(last) {
			found = true
		}
	}
	if !found {
		t.Errorf("got last_hook %v, want one of the written times", last)
	}
}

func TestRecordWithinAMinuteDoesNotRewrite(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	key := KeyOf(root)
	path := filepath.Join(dirOf(home, key), FileName)
	t1 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	if err := Record(home, key, root, "claude", t1); err != nil {
		t.Fatalf("Record: %v", err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A rewrite within the same mtime tick would go unnoticed.
	past := before.ModTime().Add(-time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}

	if err := Record(home, key, root, "claude", t1.Add(30*time.Second)); err != nil {
		t.Fatalf("Record again: %v", err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(past) || string(again) != string(content) {
		t.Errorf("project file rewritten within a minute:\nbefore %s\nafter %s", content, again)
	}

	if err := Record(home, key, root, "claude", t1.Add(61*time.Second)); err != nil {
		t.Fatalf("Record after a minute: %v", err)
	}
	got, err := List(home)
	if err != nil {
		t.Fatal(err)
	}
	if !got[0].LastHook["claude"].Equal(t1.Add(61 * time.Second)) {
		t.Errorf("got last_hook %v, want the hook after a minute", got[0].LastHook["claude"])
	}
}

func TestRecordWritesNewRootAndNewAgentAtOnce(t *testing.T) {
	home := t.TempDir()
	rootA := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	rootB := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	key := KeyOf(rootA)
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	for _, call := range []struct{ root, agent string }{{rootA, "claude"}, {rootA, "cursor"}, {rootB, "cursor"}} {
		if err := Record(home, key, call.root, call.agent, at); err != nil {
			t.Fatalf("Record: %v", err)
		}
	}
	got, err := List(home)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{rootA, rootB}; !reflect.DeepEqual(got[0].Roots, want) {
		t.Errorf("got roots %v, want %v", got[0].Roots, want)
	}
	if !got[0].LastHook["cursor"].Equal(at) {
		t.Errorf("got last_hook %v, want cursor at %v", got[0].LastHook, at)
	}
}

func TestRecordPrunesDeletedRoots(t *testing.T) {
	home := t.TempDir()
	gone := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	live := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	key := KeyOf(gone)
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := Record(home, key, gone, "claude", at); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	if err := Record(home, key, live, "claude", at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := List(home)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{live}; !reflect.DeepEqual(got[0].Roots, want) {
		t.Errorf("got roots %v, want %v", got[0].Roots, want)
	}
}

func TestRecordKeepsRootsItCannotStat(t *testing.T) {
	home := t.TempDir()
	locked := t.TempDir()
	hidden := filepath.Join(locked, "checkout")
	if err := os.Mkdir(hidden, 0o755); err != nil {
		t.Fatal(err)
	}
	live := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	key := KeyOf(live)
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := Record(home, key, hidden, "claude", at); err != nil {
		t.Fatal(err)
	}
	// A directory without search permission makes stat of its entries fail
	// with a permission error, not "does not exist".
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	if _, err := os.Stat(hidden); err == nil || os.IsNotExist(err) {
		t.Skipf("stat of %s gives %v, not a permission error (running as root?)", hidden, err)
	}
	if err := Record(home, key, live, "claude", at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := List(home)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{hidden, live}; !reflect.DeepEqual(got[0].Roots, want) {
		t.Errorf("got roots %v, want %v", got[0].Roots, want)
	}
}

func TestExistingRootPrefersLatestHook(t *testing.T) {
	old := t.TempDir()
	recent := t.TempDir()
	gone := filepath.Join(t.TempDir(), "deleted")
	t1 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	p := Project{
		Roots:    []string{old, recent, gone},
		RootHook: map[string]time.Time{old: t1, recent: t1.Add(time.Hour), gone: t1.Add(2 * time.Hour)},
	}
	got, ok := ExistingRoot(p)
	if !ok || got != recent {
		t.Errorf("got %q, %v, want %q, true", got, ok, recent)
	}
}

func TestRecordPrefersTheRootLastUsed(t *testing.T) {
	home := t.TempDir()
	rootA := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	rootB := gitRepoWithRemote(t, "git@github.com:acme/widgets.git")
	key := KeyOf(rootA)
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i, root := range []string{rootA, rootB} {
		if err := Record(home, key, root, "claude", at.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := List(home)
	if err != nil {
		t.Fatal(err)
	}
	root, ok := ExistingRoot(got[0])
	if !ok || root != rootB {
		t.Errorf("got %q, %v, want %q, true", root, ok, rootB)
	}
}

func TestExistingRoot(t *testing.T) {
	live := t.TempDir()
	gone := filepath.Join(t.TempDir(), "deleted")

	got, ok := ExistingRoot(Project{Roots: []string{gone, live}})
	if !ok || got != live {
		t.Errorf("got %q, %v, want %q, true", got, ok, live)
	}
	got, ok = ExistingRoot(Project{Roots: []string{gone}})
	if ok || got != "" {
		t.Errorf("got %q, %v, want empty, false", got, ok)
	}
}
