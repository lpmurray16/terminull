//go:build !windows

package fileopen

import (
	"os/exec"
	"runtime"
)

// Open asks the desktop environment to perform its default open action.
func Open(path string) error {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}
	return exec.Command(command, path).Start()
}
