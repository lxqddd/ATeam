//go:build windows

package pihost

import (
	"os/exec"
	"strconv"
)

func configureCommand(cmd *exec.Cmd) {}

// killProcessTree terminates pi and every process it spawned.
func killProcessTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	killer := exec.Command(
		"taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid),
	)
	if err := killer.Run(); err != nil {
		_ = cmd.Process.Kill()
	}
}
