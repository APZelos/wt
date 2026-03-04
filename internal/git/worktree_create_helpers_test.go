package git

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_slugifyWorktreeDirectoryName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "slashes are flattened", input: "feature/login", want: "feature-login"},
		{name: "backslashes are flattened", input: `feature\\login`, want: "feature-login"},
		{name: "whitespace runs are collapsed", input: "feature   login", want: "feature-login"},
		{name: "unsupported characters become dashes", input: "feat@ure#login!2026", want: "feat-ure-login-2026"},
		{name: "repeated dashes are collapsed", input: "feature---login", want: "feature-login"},
		{name: "leading and trailing dashes and dots are trimmed", input: "-.-feature-login..", want: "feature-login"},
		{name: "allowed characters are preserved", input: "Release_2026.02", want: "Release_2026.02"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, slugifyWorktreeDirectoryName(test.input))
		})
	}
}

func Test_sanitizeWorktreeDirectoryName(t *testing.T) {
	t.Run("should return error when name is empty", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName("   ", false)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrWorktreeDirectoryNameRequired)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when name is absolute", func(t *testing.T) {
		absolutePath := filepath.Join(string(filepath.Separator), "tmp", "feature")
		directoryName, err := sanitizeWorktreeDirectoryName(absolutePath, false)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrWorktreeDirectoryNameRelative)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when name contains traversal segment", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName("feature/../login", false)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrWorktreeDirectoryNameTraversal)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when windows-style traversal segment is present", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName(`feature\\..\\login`, false)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrWorktreeDirectoryNameTraversal)
		assert.Empty(t, directoryName)
	})

	t.Run("should return explicit error when slugified name is empty", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName("....", true)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrSlugifiedWorktreeNameEmpty)
		assert.Empty(t, directoryName)
	})

	t.Run("should allow safe relative names", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName("  feature/login  ", false)

		require.NoError(t, err)
		assert.Equal(t, "feature/login", directoryName)
	})

	t.Run("should return flattened output when slugify is enabled", func(t *testing.T) {
		directoryName, err := sanitizeWorktreeDirectoryName("  feature/login  ", true)

		require.NoError(t, err)
		assert.Equal(t, "feature-login", directoryName)
	})
}

func Test_resolveSubdirRootDirectoryName(t *testing.T) {
	t.Run("should return default subdir root when configured value is empty", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName("   ")

		require.NoError(t, err)
		assert.Equal(t, defaultWorktreeLayoutSubdirectoryDir, directoryName)
	})

	t.Run("should return trimmed configured subdir root directory", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName("  .wt  ")

		require.NoError(t, err)
		assert.Equal(t, ".wt", directoryName)
	})

	t.Run("should return error when configured subdir root directory is absolute", func(t *testing.T) {
		absolutePath := filepath.Join(string(filepath.Separator), "tmp", "worktrees")
		directoryName, err := resolveSubdirRootDirectoryName(absolutePath)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when configured subdir root directory is current directory", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName(".")

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when configured subdir root directory is parent directory", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName("..")

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when configured subdir root directory contains slash separator", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName("worktrees/nested")

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, directoryName)
	})

	t.Run("should return error when configured subdir root directory contains backslash separator", func(t *testing.T) {
		directoryName, err := resolveSubdirRootDirectoryName(`worktrees\\nested`)

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSubdirRootDirectoryName)
		assert.Empty(t, directoryName)
	})
}
