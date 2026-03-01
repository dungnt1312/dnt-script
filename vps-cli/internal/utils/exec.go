package utils

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Success  bool
}

func Run(name string, args ...string) (*ExecResult, error) {
	return RunWithDir("", name, args...)
}

func RunWithDir(dir, name string, args ...string) (*ExecResult, error) {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	Logger.Debug().
		Str("cmd", name).
		Strs("args", args).
		Msg("Executing command")

	err := cmd.Run()

	result := &ExecResult{
		Stdout:   strings.TrimSpace(stdout.String()),
		Stderr:   strings.TrimSpace(stderr.String()),
		ExitCode: 0,
		Success:  true,
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			result.Success = false
		}
		return result, fmt.Errorf("command failed: %s %v: %w\nstderr: %s",
			name, args, err, result.Stderr)
	}

	return result, nil
}

func RunShell(script string) (*ExecResult, error) {
	return Run("bash", "-c", script)
}

func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
