package cli

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points HOME at a temp dir for the whole package: the hook tests
// run in parallel and would otherwise append to the real
// ~/.angry-bear/events.log.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "angry-bear-cli-test-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "creating test home:", err)
		os.Exit(1)
	}
	for _, key := range []string{"HOME", "USERPROFILE"} {
		if err := os.Setenv(key, home); err != nil {
			fmt.Fprintln(os.Stderr, "setting test home:", err)
			os.Exit(1)
		}
	}
	code := m.Run()
	if err := os.RemoveAll(home); err != nil {
		fmt.Fprintln(os.Stderr, "removing test home:", err)
	}
	os.Exit(code)
}
