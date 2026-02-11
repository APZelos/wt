package shell_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/apzelos/zw/internal/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ZshInitScript(t *testing.T) {
	t.Run("should pass zsh syntax check when zsh is available", func(t *testing.T) {
		if _, err := exec.LookPath("zsh"); err != nil {
			t.Skip("zsh is not available")
		}

		script, err := shell.RenderInitScript(shell.ShellZsh)
		require.NoError(t, err)

		cmd := exec.Command("zsh", "-n")
		cmd.Stdin = strings.NewReader(script)

		output, err := cmd.CombinedOutput()
		assert.NoError(t, err, string(output))
	})
}
