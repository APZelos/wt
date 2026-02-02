package git

import (
	"fmt"
	"strings"
)

type CommandError struct {
	Args     []string
	ExitCode int
	Stderr   []byte
	Err      error
}

func (err *CommandError) Error() string {
	stderr := strings.TrimSpace(string(err.Stderr))
	if stderr == "" {
		return fmt.Sprintf("git %v failed (exit=%d)", err.Args, err.ExitCode)
	}

	return fmt.Sprintf("git %v failed (exit=%d): %s", err.Args, err.ExitCode, stderr)
}

func (err *CommandError) Unwrap() error {
	return err.Err
}
