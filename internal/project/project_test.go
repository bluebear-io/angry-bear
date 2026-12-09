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

	if err := Record(home, rootA, "claude", t1); err != nil {
		t.Fatalf("Record A: %v", err)
	}
	if err := Record(home, rootB, "cursor", t2); err != nil {
		t.Fatalf("Record B: %v", err)
	}
	if err := Record(home, rootB, "cursor", t2); err != nil {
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
	if err := Record(home, root, "claude", time.Now()); err != nil {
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
	if err := Record(home, good, "claude", time.Now()); err != nil {
		t.Fatalf("Record good: %v", err)
	}
	if err := Record(home, bad, "claude", time.Now()); err != nil {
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
			if err := Record(home, root, "claude", at); err != nil {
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
