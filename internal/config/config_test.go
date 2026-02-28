package config_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DefaultLayerConfig(t *testing.T) {
	t.Run("should default debug setting to disabled", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Debug.Enabled) {
			assert.False(t, *layerConfig.Debug.Enabled)
		}
	})

	t.Run("should default match strategy to hybrid", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		if assert.NotNil(t, layerConfig.Match.Strategy) {
			assert.Equal(t, config.MatchStrategyHybrid, *layerConfig.Match.Strategy)
		}
	})

	t.Run("should keep worktree layout unresolved by default", func(t *testing.T) {
		layerConfig := config.DefaultLayerConfig()

		assert.Nil(t, layerConfig.Worktree.Layout)
	})
}

func Test_MergeLayerConfigs(t *testing.T) {
	t.Run("should not synthesize match strategy when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Match.Strategy)
	})

	t.Run("should keep lower-priority value when higher-priority layer does not set debug", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{},
		)

		assert.True(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should apply last non-nil debug value across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
			config.LayerConfig{},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(true)}},
			config.LayerConfig{Debug: config.DebugLayerConfig{Enabled: boolPointer(false)}},
		)

		assert.False(t, runtimeConfig.Debug.Enabled)
	})

	t.Run("should keep lower-priority match strategy when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{},
		)

		assert.Equal(t, config.MatchStrategyFuzzy, runtimeConfig.Match.Strategy)
	})

	t.Run("should apply last non-nil match strategy across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyHybrid)}},
			config.LayerConfig{},
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)}},
			config.LayerConfig{Match: config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyExact)}},
		)

		assert.Equal(t, config.MatchStrategyExact, runtimeConfig.Match.Strategy)
	})

	t.Run("should not synthesize worktree layout when no layer sets it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{},
			config.LayerConfig{},
		)

		assert.Empty(t, runtimeConfig.Worktree.Layout)
	})

	t.Run("should keep lower-priority worktree layout when higher-priority layer does not set it", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(zw.WorktreeLayoutSibling)}},
			config.LayerConfig{},
		)

		assert.Equal(t, zw.WorktreeLayoutSibling, runtimeConfig.Worktree.Layout)
	})

	t.Run("should apply last non-nil worktree layout across layers", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(zw.WorktreeLayoutSibling)}},
			config.LayerConfig{},
			config.LayerConfig{Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(zw.WorktreeLayoutSubdir)}},
		)

		assert.Equal(t, zw.WorktreeLayoutSubdir, runtimeConfig.Worktree.Layout)
	})
}

func Test_ValidateRuntimeMatchStrategy(t *testing.T) {
	t.Run("should accept supported runtime strategies", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy(config.MatchStrategyHybrid)

		assert.NoError(t, err)
	})

	t.Run("should return error when runtime strategy is unresolved", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy("")

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnresolvedRuntimeMatchStrategy)
	})

	t.Run("should return error when runtime strategy is unsupported", func(t *testing.T) {
		err := config.ValidateRuntimeMatchStrategy(config.MatchStrategy("unsupported"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeMatchStrategy)
	})
}

func Test_ValidateRuntimeWorktreeLayout(t *testing.T) {
	t.Run("should accept supported runtime worktree layout", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout(zw.WorktreeLayoutSibling)

		assert.NoError(t, err)
	})

	t.Run("should allow unresolved runtime worktree layout", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout("")

		assert.NoError(t, err)
	})

	t.Run("should return error when runtime worktree layout is unsupported", func(t *testing.T) {
		err := config.ValidateRuntimeWorktreeLayout(zw.WorktreeLayout("unsupported"))

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeWorktreeLayout)
	})
}

func Test_ParseMatchStrategy(t *testing.T) {
	t.Run("should parse exact strategy", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("exact")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyExact, strategy)
	})

	t.Run("should normalize strategy input", func(t *testing.T) {
		strategy, err := config.ParseMatchStrategy("  HyBrId  ")

		assert.NoError(t, err)
		assert.Equal(t, config.MatchStrategyHybrid, strategy)
	})

	t.Run("should return error when strategy is invalid", func(t *testing.T) {
		_, err := config.ParseMatchStrategy("unknown")

		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidMatchStrategy)
		assert.ErrorContains(t, err, "invalid match strategy")
		assert.ErrorContains(t, err, "supported: exact, hybrid, fuzzy")
	})
}

func Test_ParseWorktreeLayout(t *testing.T) {
	t.Run("should parse sibling worktree layout", func(t *testing.T) {
		layout, err := config.ParseWorktreeLayout("sibling")

		assert.NoError(t, err)
		assert.Equal(t, zw.WorktreeLayoutSibling, layout)
	})

	t.Run("should normalize worktree layout input", func(t *testing.T) {
		layout, err := config.ParseWorktreeLayout("  SuBdIr  ")

		assert.NoError(t, err)
		assert.Equal(t, zw.WorktreeLayoutSubdir, layout)
	})

	t.Run("should return error when worktree layout is invalid", func(t *testing.T) {
		_, err := config.ParseWorktreeLayout("unknown")

		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeLayout)
		assert.ErrorContains(t, err, "invalid worktree layout")
		assert.ErrorContains(t, err, "supported: sibling, subdir")
	})
}

func boolPointer(value bool) *bool {
	return &value
}

func matchStrategyPointer(value config.MatchStrategy) *config.MatchStrategy {
	return &value
}

func worktreeLayoutPointer(value zw.WorktreeLayout) *zw.WorktreeLayout {
	return &value
}
