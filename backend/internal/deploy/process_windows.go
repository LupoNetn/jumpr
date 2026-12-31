//go:build windows

package deploy

import (
	"context"
	"os/exec"
	"strconv"
)

func newShellCommand(ctx context.Context, command string) *exec.Cmd {
	return exec.CommandContext(ctx, "cmd", "/C", command)
}

// configureProcessGroup is a no-op on Windows: there are no Unix process
// groups or signals. Tree cleanup goes through taskkill instead.
func configureProcessGroup(cmd *exec.Cmd) {}

func terminateProcess(cmd *exec.Cmd) error {
	return killProcessTree(cmd)
}

// killProcessTree kills the shell and everything it spawned (npm -> node,
// cmd -> binary) via taskkill /T, falling back to Process.Kill.
func killProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	if err := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F").Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
