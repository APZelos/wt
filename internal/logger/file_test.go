package logger_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_FileLogger(t *testing.T) {
	t.Run("should satisfy the Logger interface", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")
		log, err := logger.New(path)
		require.NoError(t, err)
		defer func() { require.NoError(t, log.Close()) }()

		var _ wt.Logger = log
	})

	t.Run("should write session separator on creation", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")
		log, err := logger.New(path)
		require.NoError(t, err)
		require.NoError(t, log.Close())

		content, err := os.ReadFile(path)
		require.NoError(t, err)

		pattern := `^={18} wt session \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z ={18}\n$`
		assert.Regexp(t, regexp.MustCompile(pattern), string(content))
	})

	t.Run("should write DEBUG lines with correct format", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")
		log, err := logger.New(path)
		require.NoError(t, err)

		log.Debug("executing command: %s", "worktree list")
		require.NoError(t, log.Close())

		lines := readLines(t, path)
		require.Len(t, lines, 2)

		pattern := `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z \[DEBUG\] executing command: worktree list$`
		assert.Regexp(t, regexp.MustCompile(pattern), lines[1])
	})

	t.Run("should write ERROR lines with correct format", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")
		log, err := logger.New(path)
		require.NoError(t, err)

		log.Error("git command failed: %s", "exit status 128")
		require.NoError(t, log.Close())

		lines := readLines(t, path)
		require.Len(t, lines, 2)

		pattern := `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z \[ERROR\] git command failed: exit status 128$`
		assert.Regexp(t, regexp.MustCompile(pattern), lines[1])
	})

	t.Run("should append to existing file content", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")

		first, err := logger.New(path)
		require.NoError(t, err)
		first.Debug("first session")
		require.NoError(t, first.Close())

		second, err := logger.New(path)
		require.NoError(t, err)
		second.Debug("second session")
		require.NoError(t, second.Close())

		lines := readLines(t, path)
		require.Len(t, lines, 4)

		separatorPattern := `^={18} wt session .+ ={18}$`
		assert.Regexp(t, regexp.MustCompile(separatorPattern), lines[0])
		assert.Contains(t, lines[1], "first session")
		assert.Regexp(t, regexp.MustCompile(separatorPattern), lines[2])
		assert.Contains(t, lines[3], "second session")
	})

	t.Run("should return error when directory creation fails", func(t *testing.T) {
		path := filepath.Join("/dev/null", "impossible", "debug.log")

		_, err := logger.New(path)

		assert.Error(t, err)
	})

	t.Run("should not interleave lines under concurrent writes", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "debug.log")
		log, err := logger.New(path)
		require.NoError(t, err)

		var wg sync.WaitGroup
		iterations := 100
		goroutines := 10

		for id := range goroutines {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for iter := range iterations {
					log.Debug("goroutine %d iteration %d", id, iter)
				}
			}()
		}

		wg.Wait()
		require.NoError(t, log.Close())

		lines := readLines(t, path)
		// 1 separator + (goroutines * iterations) log lines
		assert.Len(t, lines, 1+goroutines*iterations)

		linePattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z \[DEBUG\] goroutine \d+ iteration \d+$`)
		for _, line := range lines[1:] {
			assert.Regexp(t, linePattern, line)
		}
	})
}

func Test_DefaultPath(t *testing.T) {
	t.Run("should use XDG_STATE_HOME when set", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "/custom/state")

		path, err := logger.DefaultPath()

		require.NoError(t, err)
		assert.Equal(t, "/custom/state/wt/debug.log", path)
	})

	t.Run("should fall back to HOME/.local/state when XDG_STATE_HOME is not set", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "/home/user")

		path, err := logger.DefaultPath()

		require.NoError(t, err)
		assert.Equal(t, "/home/user/.local/state/wt/debug.log", path)
	})

	t.Run("should return error when neither variable is set", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "")

		path, err := logger.DefaultPath()

		require.Error(t, err)
		assert.ErrorIs(t, err, logger.ErrLoggerStateHomeUnavailable)
		assert.Empty(t, path)
	})
}

func readLines(t *testing.T, path string) []string {
	t.Helper()

	file, err := os.Open(path)
	require.NoError(t, err)
	defer func() { _ = file.Close() }()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	require.NoError(t, scanner.Err())

	return lines
}
