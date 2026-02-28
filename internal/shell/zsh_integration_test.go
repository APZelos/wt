package shell_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/apzelos/wt/internal/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ZshInitIntegration(t *testing.T) {
	t.Run("should define wt function in isolated zsh session", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		stdout, stderr, err := harness.runNonTTY(`typeset -f wt >/dev/null`)

		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("should pass through version subcommand without changing directory in tty mode", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		output, err := harness.runTTY(t, strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
captured="$(wt version)"
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
print "__OUT__:${captured}"
`))

		require.NoError(t, err)
		assert.Contains(t, output, "__STATUS__:0")
		assert.Contains(t, output, "__PWD__:"+harness.startDir)
		assert.Contains(t, output, "__OUT__:version:"+harness.startDir)
	})

	t.Run("should change directory for successful navigation output in tty mode", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		output, err := harness.runTTY(t, strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt navigate
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
`))

		require.NoError(t, err)
		assert.Contains(t, output, "__STATUS__:0")
		assert.Contains(t, output, "__PWD__:"+harness.targetDir)
	})

	t.Run("should keep working directory unchanged and return cancel status in tty mode", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		output, err := harness.runTTY(t, strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt cancel
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
exit $exit_code
`))

		require.Error(t, err)
		assertExitCode(t, err, 130)
		assert.Contains(t, output, "__STATUS__:130")
		assert.Contains(t, output, "__PWD__:"+harness.startDir)
	})

	t.Run("should print multiline output and keep directory unchanged in tty mode", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		output, err := harness.runTTY(t, strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt multiline
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
`))

		require.NoError(t, err)
		assert.Equal(t, 2, strings.Count(output, harness.targetDir))
		assert.Contains(t, output, "__STATUS__:0")
		assert.Contains(t, output, "__PWD__:"+harness.startDir)
	})

	t.Run("should print non-directory output and keep directory unchanged in tty mode", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		output, err := harness.runTTY(t, strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt notdir
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
`))

		require.NoError(t, err)
		assert.Contains(t, output, harness.notDirPath)
		assert.Contains(t, output, "__STATUS__:0")
		assert.Contains(t, output, "__PWD__:"+harness.startDir)
	})

	t.Run("should bypass auto-cd when stdout is not a tty", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		stdout, stderr, err := harness.runNonTTY(strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt navigate
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
`))

		require.NoError(t, err)
		assert.Contains(t, stdout, harness.targetDir)
		assert.Contains(t, stdout, "__STATUS__:0")
		assert.Contains(t, stdout, "__PWD__:"+harness.startDir)
		assert.Empty(t, stderr)
	})

	t.Run("should keep diagnostics on stderr for failed navigation", func(t *testing.T) {
		harness := newZshIntegrationHarness(t)

		stdout, stderr, err := harness.runNonTTY(strings.TrimSpace(`
builtin cd -- "$WT_START_DIR"
wt error
exit_code=$?
print "__STATUS__:${exit_code}"
print "__PWD__:${PWD}"
exit $exit_code
`))

		require.Error(t, err)
		assertExitCode(t, err, 2)
		assert.Contains(t, stdout, "__STATUS__:2")
		assert.Contains(t, stdout, "__PWD__:"+harness.startDir)
		assert.NotContains(t, stdout, "stub navigation error")
		assert.Contains(t, stderr, "stub navigation error")
	})
}

type zshIntegrationHarness struct {
	env        []string
	startDir   string
	targetDir  string
	notDirPath string
}

func newZshIntegrationHarness(t *testing.T) *zshIntegrationHarness {
	t.Helper()

	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh is not available")
	}

	tmpDir := t.TempDir()

	startDir := filepath.Join(tmpDir, "start")
	require.NoError(t, os.Mkdir(startDir, 0o755))

	targetDir := filepath.Join(tmpDir, "target")
	require.NoError(t, os.Mkdir(targetDir, 0o755))

	notDirPath := filepath.Join(tmpDir, "not-a-directory")
	require.NoError(t, os.WriteFile(notDirPath, []byte("not a directory"), 0o644))

	initScript, err := shell.RenderInitScript(shell.ShellZsh)
	require.NoError(t, err)

	initScriptPath := filepath.Join(tmpDir, "wt-init.zsh")
	require.NoError(t, os.WriteFile(initScriptPath, []byte(initScript), 0o644))

	binDir := filepath.Join(tmpDir, "bin")
	require.NoError(t, os.Mkdir(binDir, 0o755))

	stubPath := filepath.Join(binDir, "wt")
	require.NoError(t, os.WriteFile(stubPath, []byte(stubWtExecutable), 0o755))

	env := prepareEnvironment(binDir)
	env = append(env,
		"WT_INIT_SCRIPT_PATH="+initScriptPath,
		"WT_START_DIR="+startDir,
		"WT_NAV_PATH="+targetDir,
		"WT_NOT_DIR_PATH="+notDirPath,
	)

	return &zshIntegrationHarness{
		env:        env,
		startDir:   startDir,
		targetDir:  targetDir,
		notDirPath: notDirPath,
	}
}

func (h *zshIntegrationHarness) runNonTTY(userCommands string) (string, string, error) {
	cmd := exec.Command("zsh", "-f", "-c", ". \"$WT_INIT_SCRIPT_PATH\"\n"+userCommands)
	cmd.Env = h.env

	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

func (h *zshIntegrationHarness) runTTY(t *testing.T, userCommands string) (string, error) {
	t.Helper()

	if runtime.GOOS != "darwin" {
		t.Skip("tty integration checks currently require BSD script utility")
	}

	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script is not available")
	}

	cmd := exec.Command("script", "-q", "/dev/null", "zsh", "-f", "-c", ". \"$WT_INIT_SCRIPT_PATH\"\n"+userCommands)
	cmd.Env = h.env

	output, err := cmd.CombinedOutput()

	return normalizeTTYOutput(string(output)), err
}

func prepareEnvironment(binDir string) []string {
	env := make([]string, 0, len(os.Environ())+1)
	for _, envVar := range os.Environ() {
		if strings.HasPrefix(envVar, "PATH=") {
			continue
		}

		env = append(env, envVar)
	}

	env = append(env, "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	return env
}

func normalizeTTYOutput(output string) string {
	replacer := strings.NewReplacer("\r", "", "\x04", "", "\x08", "")

	return replacer.Replace(output)
}

func assertExitCode(t *testing.T, err error, want int) {
	t.Helper()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, want, exitErr.ExitCode())
}

const stubWtExecutable = `#!/bin/sh
case "${1-}" in
  version)
    printf 'version:%s\n' "$PWD"
    ;;
  help)
    printf 'help:%s\n' "$PWD"
    ;;
  cancel)
    exit 130
    ;;
  error)
    printf 'stub navigation error\n' >&2
    exit 2
    ;;
  multiline)
    printf '%s\n%s\n' "$WT_NAV_PATH" "$WT_NAV_PATH"
    ;;
  notdir)
    printf '%s\n' "$WT_NOT_DIR_PATH"
    ;;
  *)
    printf '%s\n' "$WT_NAV_PATH"
    ;;
esac
`
