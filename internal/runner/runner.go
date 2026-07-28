package runner

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type Result struct {
	Command string
	Output  string
	Err     error
}

func Run(directory, command string) Result {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		shell := os.Getenv("COMSPEC")
		if shell == "" {
			shell = "cmd.exe"
		}
		cmd = exec.Command(shell, "/D", "/S", "/C", command)
	} else {
		cmd = exec.Command("sh", "-lc", command)
	}
	cmd.Dir = directory

	output, err := cmd.CombinedOutput()
	text := strings.TrimRight(string(output), "\r\n")
	if text == "" && err == nil {
		text = "(command completed without output)"
	}
	if err != nil && text == "" {
		text = err.Error()
	} else if err != nil {
		text = fmt.Sprintf("%s\n\n[%v]", text, err)
	}
	return Result{Command: command, Output: text, Err: err}
}
