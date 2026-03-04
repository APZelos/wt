package config_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RenderLayerConfigTOML(t *testing.T) {
	t.Run("should render only worktree section when layout is configured", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSibling)},
		})

		require.NoError(t, err)
		assert.Equal(t, "[worktree]\nlayout = 'sibling'\n", output)
	})

	t.Run("should render only worktree section when sibling format is configured", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{SiblingFormat: stringPointer("${REPO}-${WORKTREE}")},
		})

		require.NoError(t, err)
		assert.Equal(t, "[worktree]\nsibling_format = '${REPO}-${WORKTREE}'\n", output)
	})

	t.Run("should render only worktree section when slugify is configured", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{Slugify: boolPointer(false)},
		})

		require.NoError(t, err)
		assert.Equal(t, "[worktree]\nslugify = false\n", output)
	})

	t.Run("should render only worktree section when subdir directory is configured", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{SubdirDir: stringPointer(".wt")},
		})

		require.NoError(t, err)
		assert.Equal(t, "[worktree]\nsubdir_dir = '.wt'\n", output)
	})

	t.Run("should render all configured sections and preserve configured values", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Debug:    config.DebugLayerConfig{Enabled: boolPointer(true)},
			Match:    config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyFuzzy)},
			Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSubdir), SiblingFormat: stringPointer("wt-${WORKTREE}-from-${REPO}"), SubdirDir: stringPointer(".wt"), Slugify: boolPointer(true)},
		})

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'fuzzy'\n\n[worktree]\nlayout = 'subdir'\nsibling_format = 'wt-${WORKTREE}-from-${REPO}'\nsubdir_dir = '.wt'\nslugify = true\n", output)
	})

	t.Run("should return error when worktree layout value is invalid", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayout("unknown"))},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeLayout)
		assert.ErrorContains(t, err, "invalid worktree layout")
		assert.Empty(t, output)
	})

	t.Run("should return error when worktree subdir directory is invalid", func(t *testing.T) {
		output, err := config.RenderLayerConfigTOML(config.LayerConfig{
			Worktree: config.WorktreeLayerConfig{SubdirDir: stringPointer("../worktrees")},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidWorktreeSubdirDir)
		assert.ErrorContains(t, err, "invalid worktree subdir directory")
		assert.Empty(t, output)
	})

	t.Run("should return deterministic output across calls", func(t *testing.T) {
		layerConfig := config.LayerConfig{
			Debug:    config.DebugLayerConfig{Enabled: boolPointer(false)},
			Match:    config.MatchLayerConfig{Strategy: matchStrategyPointer(config.MatchStrategyExact)},
			Worktree: config.WorktreeLayerConfig{Layout: worktreeLayoutPointer(wt.WorktreeLayoutSibling), SiblingFormat: stringPointer("${REPO}-${WORKTREE}"), SubdirDir: stringPointer(".worktrees"), Slugify: boolPointer(true)},
		}

		firstOutput, firstErr := config.RenderLayerConfigTOML(layerConfig)
		secondOutput, secondErr := config.RenderLayerConfigTOML(layerConfig)

		require.NoError(t, firstErr)
		require.NoError(t, secondErr)
		assert.Equal(t, firstOutput, secondOutput)
	})
}
