package git_test

import (
	"testing"

	"github.com/apzelos/zw/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_New(t *testing.T) {
	t.Run("should return constructor error when runner dependency is missing", func(t *testing.T) {
		client, err := git.New(git.Deps{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "runner is required")
		assert.Nil(t, client)
	})

	t.Run("should create client when runner dependency is provided", func(t *testing.T) {
		client, err := git.New(git.Deps{Runner: &MockRunner{}})

		require.NoError(t, err)
		assert.NotNil(t, client)
	})
}
