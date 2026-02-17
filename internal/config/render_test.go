package config_test

import (
	"testing"

	"github.com/apzelos/zw/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_RenderRuntimeConfigTOML(t *testing.T) {
	t.Run("should render debug and matching sections with defaults from layer resolution", func(t *testing.T) {
		runtimeConfig := config.MergeLayerConfigs(config.DefaultLayerConfig())

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n\n[matching]\nstrategy = 'hybrid'\n", output)
	})

	t.Run("should return error when runtime strategy is unresolved", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "unresolved runtime match strategy")
		assert.Empty(t, output)
	})

	t.Run("should return error when runtime strategy is unsupported", func(t *testing.T) {
		output, err := config.RenderRuntimeConfigTOML(config.RuntimeConfig{
			Matching: config.MatchingConfig{Strategy: config.MatchStrategy("unsupported")},
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported runtime match strategy")
		assert.Empty(t, output)
	})

	t.Run("should render debug and matching sections with configured values", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Matching: config.MatchingConfig{Strategy: config.MatchStrategyExact},
		}

		output, err := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[matching]\nstrategy = 'exact'\n", output)
	})

	t.Run("should return deterministic output across calls", func(t *testing.T) {
		runtimeConfig := config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Matching: config.MatchingConfig{Strategy: config.MatchStrategyExact},
		}

		firstOutput, firstErr := config.RenderRuntimeConfigTOML(runtimeConfig)
		secondOutput, secondErr := config.RenderRuntimeConfigTOML(runtimeConfig)

		require.NoError(t, firstErr)
		require.NoError(t, secondErr)
		assert.Equal(t, firstOutput, secondOutput)
	})
}
