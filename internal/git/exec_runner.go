package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
)

type ExecRunner struct {
	// Optional: run git in this directory.
	// If empty, inherits process working directory.
	Dir string

	// Optional: override process environment.
	// If nil, inherits the current process environment.
	//
	// This can be useful to force stable (English) git diagnostics for error mapping.
	// Example: append(os.Environ(), "LC_ALL=C")
	Env []string
}

func (runner *ExecRunner) Run(ctx context.Context, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if runner.Dir != "" {
		cmd.Dir = runner.Dir
	}
	if runner.Env != nil {
		cmd.Env = runner.Env
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if ctxerr := ctx.Err(); ctxerr != nil {
			return stdout.Bytes(), stderr.Bytes(), fmt.Errorf("git %v: %w", args, ctxerr)
		}

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			cmderr := CommandError{
				Args:     args,
				ExitCode: exitErr.ExitCode(),
				Stderr:   stderr.Bytes(),
				Err:      err,
			}

			return stdout.Bytes(), stderr.Bytes(), &cmderr
		}

		return stdout.Bytes(), stderr.Bytes(), fmt.Errorf("exec git %v: %w", args, err)
	}

	return stdout.Bytes(), stderr.Bytes(), nil
}
