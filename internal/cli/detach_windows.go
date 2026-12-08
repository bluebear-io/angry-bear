//go:build windows

package cli

import (
	"os/exec"
	"syscall"
)

// Process creation flags of a detached background process (Win32).
const (
	createNewProcessGroup = 0x00000200
	detachedProcess       = 0x00000008
)

// detach starts c in its own process group with no console, so it outlives
// the hook that started it and opens no window.
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | detachedProcess, HideWindow: true}
}
