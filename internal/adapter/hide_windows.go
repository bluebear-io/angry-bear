//go:build windows

package adapter

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a judge session from opening a console window: the
// background judge has no console, so Windows would open one for it.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
