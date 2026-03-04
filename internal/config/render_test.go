package config_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RenderRuntimeConfigTOML(t *testing.T) {
	t.Run("should render debug and match sections with defaults from layer resolution when worktree layout is unresolved", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(config.DefaultLayerConfig())

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n\n[match]\nstrategy = 'hybrid'\n", output)
	})

	t.Run("should return error when runtime strategy is unresolved", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{})

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnresolvedRuntimeMatchStrategy)
		assert.Empty(t, output)
	})

	t.Run("should return error when runtime strategy is unsupported", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{
			Match: config.MatchConfig{Strategy: config.MatchStrategy("unsupported")},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeMatchStrategy)
		assert.Empty(t, output)
	})

	t.Run("should render debug and match sections with configured values", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug: config.DebugConfig{Enabled: true},
			Match: config.MatchConfig{Strategy: config.MatchStrategyExact},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'exact'\n", output)
	})

	t.Run("should render worktree section when runtime worktree layout is configured", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{Layout: wt.WorktreeLayoutSibling, SiblingFormat: "${REPO}-${WORKTREE}"},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'exact'\n\n[worktree]\nlayout = 'sibling'\nsibling_format = '${REPO}-${WORKTREE}'\n", output)
	})

	t.Run("should render worktree section when runtime sibling format is configured", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{SiblingFormat: "wt-${WORKTREE}-from-${REPO}"},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'exact'\n\n[worktree]\nsibling_format = 'wt-${WORKTREE}-from-${REPO}'\n", output)
	})

	t.Run("should render worktree section when runtime subdir directory is configured", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{SubdirDir: ".wt"},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'exact'\n\n[worktree]\nsubdir_dir = '.wt'\n", output)
	})

	t.Run("should render worktree section when runtime slugify is enabled", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{Slugify: true},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'exact'\n\n[worktree]\nslugify = true\n", output)
	})

	t.Run("should return error when runtime worktree layout is unsupported", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{Layout: wt.WorktreeLayout("unsupported")},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, config.ErrUnsupportedRuntimeWorktreeLayout)
		assert.Empty(t, output)
	})

	t.Run("should return deterministic output across calls", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyExact},
			Worktree: config.WorktreeConfig{Layout: wt.WorktreeLayoutSibling, SiblingFormat: "${REPO}-${WORKTREE}", SubdirDir: ".worktrees", Slugify: true},
		}

		firstOutput, firstErr := config.RenderRuntimeConfigTOML(runtimeConfig)
		secondOutput, secondErr := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, firstErr)
		require.NoError(t, secondErr)
		assert.Equal(t, firstOutput, secondOutput)
	})
}
