package config_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseLayerConfigTOML(t *testing.T) {
	t.Run("should decode known TOML fields into a layer config", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[debug]\nenabled = true\n\n[match]\nstrategy = \"fuzzy\"\n\n[worktree]\nlayout = \"sibling\"\nsibling_format = \"${REPO}-${WORKTREE}\"\nsubdir_dir = \".wt\"\nslugify = true\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.True(t, *layerConfig.Debug.Enabled)
		}
		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyFuzzy, *layerConfig.Match.Strategy)
		}
		if assert.NotNil(t, layerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSibling, *layerConfig.Worktree.Layout)
		}
		if assert.NotNil(t, layerConfig.Worktree.SiblingFormat) {
			assert.Equal(t, "${REPO}-${WORKTREE}", *layerConfig.Worktree.SiblingFormat)
		}
		if assert.NotNil(t, layerConfig.Worktree.SubdirDir) {
			assert.Equal(t, ".wt", *layerConfig.Worktree.SubdirDir)
		}
		if assert.NotNil(t, layerConfig.Worktree.Slugify) {
			assert.True(t, *layerConfig.Worktree.Slugify)
		}
	})

	t.Run("should decode worktree slugify values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[worktree]\nslugify = false\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Worktree.Slugify) {
			assert.False(t, *layerConfig.Worktree.Slugify)
		}
	})

	t.Run("should normalize match strategy values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[match]\nstrategy = \" HyBrId \"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyHybrid, *layerConfig.Match.Strategy)
		}
	})

	t.Run("should normalize worktree layout values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[worktree]\nlayout = \" SuBdIr \"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Worktree.Layout) {
			assert.Equal(t, wt.WorktreeLayoutSubdir, *layerConfig.Worktree.Layout)
		}
	})

	t.Run("should normalize worktree sibling format values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsibling_format = \"  wt-${WORKTREE}-from-${REPO}  \"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Worktree.SiblingFormat) {
			assert.Equal(t, "wt-${WORKTREE}-from-${REPO}", *layerConfig.Worktree.SiblingFormat)
		}
	})

	t.Run("should normalize worktree subdir directory values", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"  .wt  \"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Worktree.SubdirDir) {
			assert.Equal(t, ".wt", *layerConfig.Worktree.SubdirDir)
		}
	})

	t.Run("should return error when TOML contains unknown keys", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[debug]\nunknown = true\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "strict mode")
	})

	t.Run("should return error when TOML field type mismatches schema", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[debug]\nenabled = \"yes\"\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot decode")
	})

	t.Run("should return error when slugify field type mismatches schema", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nslugify = \"yes\"\n"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot decode")
	})

	t.Run("should return error when match strategy is invalid", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[match]\nstrategy = \"unknown\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidMatchStrategy)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})

	t.Run("should return error when worktree layout is invalid", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nlayout = \"unknown\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeLayout)
		assert.ErrorContains(t, err, "invalid worktree layout")
		assert.ErrorContains(t, err, "supported: sibling, subdir")
	})

	t.Run("should return error when worktree sibling format has unsupported variable", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsibling_format = \"${FOO}-${WORKTREE}\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedSiblingFormatVariable)
		assert.ErrorContains(t, err, "supported: REPO, WORKTREE")
	})

	t.Run("should return error when worktree sibling format omits WORKTREE variable", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsibling_format = \"${REPO}-preview\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrSiblingFormatWorktreeVariableMissing)
	})

	t.Run("should return error when worktree sibling format placeholder syntax is malformed", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsibling_format = \"${REPO-${WORKTREE}\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSiblingFormat)
	})

	t.Run("should return error when worktree subdir directory is empty", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"   \"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is absolute", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"/tmp/worktrees\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is current directory", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \".\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory is parent directory", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"..\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory contains slash separator", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"worktrees/nested\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return error when worktree subdir directory contains backslash separator", func(t *testing.T) {
		_, err := config.ParseLayerConfigTOML([]byte("[worktree]\nsubdir_dir = \"worktrees\\\\nested\"\n"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
	})

	t.Run("should return unset values when TOML is empty", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte{})

		require.NoError(t, err)
		assert.Nil(t, layerConfig.Debug.Enabled)
		assert.Nil(t, layerConfig.Match.Strategy)
		assert.Nil(t, layerConfig.Worktree.Layout)
		assert.Nil(t, layerConfig.Worktree.SiblingFormat)
		assert.Nil(t, layerConfig.Worktree.SubdirDir)
		assert.Nil(t, layerConfig.Worktree.Slugify)
	})
}
