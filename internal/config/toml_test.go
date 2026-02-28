package config_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseLayerConfigTOML(t *testing.T) {
	t.Run("should decode known TOML fields into a layer config", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte("[debug]\nenabled = true\n\n[match]\nstrategy = \"fuzzy\"\n\n[worktree]\nlayout = \"sibling\"\n"))

		require.NoError(t, err)
		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.True(t, *layerConfig.Debug.Enabled)
		}
		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyFuzzy, *layerConfig.Match.Strategy)
		}
		if assert.NotNil(t, layerConfig.Worktree.Layout) {
			assert.Equal(t, zw.WorktreeLayoutSibling, *layerConfig.Worktree.Layout)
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
			assert.Equal(t, zw.WorktreeLayoutSubdir, *layerConfig.Worktree.Layout)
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

	t.Run("should return unset values when TOML is empty", func(t *testing.T) {
		layerConfig, err := config.ParseLayerConfigTOML([]byte{})

		require.NoError(t, err)
		assert.Nil(t, layerConfig.Debug.Enabled)
		assert.Nil(t, layerConfig.Match.Strategy)
		assert.Nil(t, layerConfig.Worktree.Layout)
	})
}
