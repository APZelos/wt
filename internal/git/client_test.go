package git_test

import (
	"testing"

	"github.com/apzelos/wt/internal/git"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_New(t *testing.T) {
	t.Run("should return constructor error when runner dependency is missing", func(t *testing.T) {
		client, err := git.New(git.Deps{}, git.Options{})

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrClientRunnerRequired)
		assert.Nil(t, client)
	})

	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		client, err := git.New(git.Deps{Runner: &MockRunner{}}, git.Options{})

		require.Error(t, err)
		assert.ErrorIs(t, err, git.ErrClientLoggerRequired)
		assert.Nil(t, client)
	})

	t.Run("should create client when runner and logger dependencies are provided", func(t *testing.T) {
		client, err := git.New(git.Deps{Runner: &MockRunner{}, Logger: logger.NewNoop()}, git.Options{})

		require.NoError(t, err)
		assert.NotNil(t, client)
	})

	t.Run("should create client when sibling format option is provided", func(t *testing.T) {
		client, err := git.New(
			git.Deps{Runner: &MockRunner{}, Logger: logger.NewNoop()},
			git.Options{SiblingFormat: " ${REPO}-${WORKTREE} "},
		)

		require.NoError(t, err)
		assert.NotNil(t, client)
	})

	t.Run("should create client when slugify option is enabled", func(t *testing.T) {
		client, err := git.New(
			git.Deps{Runner: &MockRunner{}, Logger: logger.NewNoop()},
			git.Options{Slugify: true},
		)

		require.NoError(t, err)
		assert.NotNil(t, client)
	})

	t.Run("should create client when subdir directory option is provided", func(t *testing.T) {
		client, err := git.New(
			git.Deps{Runner: &MockRunner{}, Logger: logger.NewNoop()},
			git.Options{SubdirDir: " .wt "},
		)

		require.NoError(t, err)
		assert.NotNil(t, client)
	})
}
