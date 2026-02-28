package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/apzelos/wt/internal/shell"
	"github.com/spf13/cobra"
)

type initCommandHandler func(cmd *cobra.Command, shellInput string) error

var (
	ErrInitHandlerRequired       = errors.New("init handler is required")
	ErrInitShellArgumentRequired = errors.New("missing shell argument")
	ErrInitTooManyArguments      = errors.New("accepts 1 arg(s)")
)

func newInitCommand(handle initCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, ErrInitHandlerRequired
	}

	return &cobra.Command{
		Use:   "init <shell>",
		Short: "Print shell integration script",
		Long: strings.TrimSpace(`Print shell integration script for wt.

Add this output to your shell startup file manually, for example:

  eval "$(wt init zsh)"

Navigation mode contract:
  - success: stdout contains one absolute directory path and exit status is 0
  - cancel/error: stdout is empty and exit status is non-zero
  - diagnostics are written to stderr`),
		Example: strings.TrimSpace(`eval "$(wt init zsh)"
wt <query>
cd "$(wt <query>)"`),
		Args:          validateInitArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return handle(cmd, args[0])
		},
	}, nil
}

func validateInitArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%w (supported: %s)", ErrInitShellArgumentRequired, shell.ShellZsh)
	}

	if len(args) > 1 {
		return fmt.Errorf("%w, received %d", ErrInitTooManyArguments, len(args))
	}

	return nil
}
