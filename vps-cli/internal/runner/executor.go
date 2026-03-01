package runner

import (
	"bytes"
	"os"
	"os/exec"
	"strings"

	"github.com/rs/zerolog/log"
)

type Executor struct {
	DryRun bool
}

func NewExecutor(dryRun bool) *Executor {
	return &Executor{DryRun: dryRun}
}

func (e *Executor) Run(name string, args ...string) (string, error) {
	log.Debug().Str("cmd", name).Strs("args", args).Msg("executing")

	if e.DryRun {
		log.Info().Msgf("[DRY-RUN] %s %s", name, strings.Join(args, " "))
		return "", nil
	}

	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		log.Error().Err(err).Str("stderr", stderr.String()).Msg("command failed")
		return stderr.String(), err
	}

	return stdout.String(), nil
}

func (e *Executor) RunWithSudo(name string, args ...string) (string, error) {
	if os.Geteuid() != 0 {
		allArgs := append([]string{name}, args...)
		return e.Run("sudo", allArgs...)
	}
	return e.Run(name, args...)
}

func (e *Executor) RunWithInput(input string, name string, args ...string) (string, error) {
	log.Debug().Str("cmd", name).Strs("args", args).Msg("executing with input")

	if e.DryRun {
		log.Info().Msgf("[DRY-RUN] %s %s (with stdin)", name, strings.Join(args, " "))
		return "", nil
	}

	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		log.Error().Err(err).Str("stderr", stderr.String()).Msg("command failed")
		return stderr.String(), err
	}

	return stdout.String(), nil
}

func (e *Executor) RunInteractive(name string, args ...string) error {
	log.Debug().Str("cmd", name).Strs("args", args).Msg("executing interactive")

	if e.DryRun {
		log.Info().Msgf("[DRY-RUN] %s %s", name, strings.Join(args, " "))
		return nil
	}

	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (e *Executor) Output(name string, args ...string) (string, error) {
	log.Debug().Str("cmd", name).Strs("args", args).Msg("getting output")

	if e.DryRun {
		return "", nil
	}

	cmd := exec.Command(name, args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func (e *Executor) Exists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
