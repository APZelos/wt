package command

import (
	"fmt"
	"io"
	"strings"

	"github.com/apzelos/zw/internal/shell"
	"github.com/spf13/cobra"
)

var initCommand = &cobra.Command{
	Use:   "init <shell>",
	Short: "Print shell integration script",
	Long: strings.TrimSpace(`Print shell integration script for zw.

Add this output to your shell startup file manually, for example:

  eval "$(zw init zsh)"

Navigation mode contract:
  - success: stdout contains one absolute directory path and exit status is 0
  - cancel/error: stdout is empty and exit status is non-zero
  - diagnostics are written to stderr`),
	Example: strings.TrimSpace(`eval "$(zw init zsh)"
zw <query>
cd "$(zw <query>)"`),
	Args:         validateInitArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetShell := normalizeInitShellInput(args[0])

		script, err := shell.RenderInitScript(targetShell)
		if err != nil {
			return err
		}

		_, err = io.WriteString(cmd.OutOrStdout(), script)
		return err
	},
}

func init() {
	root.AddCommand(initCommand)
}

func normalizeInitShellInput(input string) shell.Shell {
	return shell.Shell(strings.ToLower(strings.TrimSpace(input)))
}

func validateInitArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing shell argument (supported: %s)", shell.ShellZsh)
	}

	if len(args) > 1 {
		return fmt.Errorf("accepts 1 arg(s), received %d", len(args))
	}

	return nil
}
