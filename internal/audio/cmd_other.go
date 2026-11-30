//go:build !windows

package audio

import "os/exec"

func configureCommand(cmd *exec.Cmd) {}
