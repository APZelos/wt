package shell_test

import (
	"strings"
	"testing"

	"github.com/apzelos/zw/internal/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RenderInitScript(t *testing.T) {
	t.Run("should render zsh script for zsh", func(t *testing.T) {
		script, err := shell.RenderInitScript(shell.ShellZsh)

		require.NoError(t, err)
		assert.NotEmpty(t, script)
		assert.True(t, strings.HasSuffix(script, "\n"))
	})

	t.Run("should return unsupported shell error for unknown shell", func(t *testing.T) {
		script, err := shell.RenderInitScript(shell.Shell("fish"))

		require.Error(t, err)
		assert.Empty(t, script)
		assert.ErrorIs(t, err, shell.ErrUnsupportedShell)
		assert.EqualError(t, err, `unsupported shell "fish" (supported: zsh)`)
	})

	t.Run("should return deterministic output across calls", func(t *testing.T) {
		first, err := shell.RenderInitScript(shell.ShellZsh)
		require.NoError(t, err)

		second, err := shell.RenderInitScript(shell.ShellZsh)
		require.NoError(t, err)

		assert.Equal(t, first, second)
	})

	markers := []struct {
		name   string
		needle string
	}{
		{
			name:   "should include recursion-safe command call",
			needle: `command zw "$@"`,
		},
		{
			name:   "should include zsh option isolation",
			needle: "emulate -L zsh",
		},
		{
			name:   "should include guarded directory change",
			needle: `builtin cd -- "$output"`,
		},
		{
			name:   "should include pass-through subcommand guard",
			needle: "__zw_is_passthrough_subcommand",
		},
		{
			name:   "should include non-tty bypass guard",
			needle: "[[ ! -t 1 ]]",
		},
	}

	for _, marker := range markers {
		t.Run(marker.name, func(t *testing.T) {
			script, err := shell.RenderInitScript(shell.ShellZsh)

			require.NoError(t, err)
			assert.Contains(t, script, marker.needle)
		})
	}
}
