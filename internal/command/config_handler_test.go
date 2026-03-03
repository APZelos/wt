package command_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/command"
	"github.com/apzelos/wt/internal/config"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ConfigHandler(t *testing.T) {
	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		handler, err := command.NewConfigHandler(command.ConfigHandlerDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrConfigHandlerLoggerRequired)
		assert.Nil(t, handler)
	})

	t.Run("should write effective runtime config to output when debug is disabled", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})
		runtimeConfig := config.MergeLayerConfigs(config.DefaultLayerConfig())

		var output bytes.Buffer
		err := handler.Handle(&output, runtimeConfig)

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = false\n\n[match]\nstrategy = 'hybrid'\n", output.String())
	})

	t.Run("should write effective runtime config to output when debug is enabled", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, config.RuntimeConfig{
			Debug: config.DebugConfig{Enabled: true},
			Match: config.MatchConfig{Strategy: config.MatchStrategyFuzzy},
		})

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'fuzzy'\n", output.String())
	})

	t.Run("should include worktree section in output when runtime layout is resolved", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyFuzzy},
			Worktree: config.WorktreeConfig{Layout: wt.WorktreeLayoutSubdir},
		})

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'fuzzy'\n\n[worktree]\nlayout = 'subdir'\n", output.String())
	})

	t.Run("should include worktree sibling format in output when runtime sibling format is resolved", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, config.RuntimeConfig{
			Debug:    config.DebugConfig{Enabled: true},
			Match:    config.MatchConfig{Strategy: config.MatchStrategyFuzzy},
			Worktree: config.WorktreeConfig{SiblingFormat: "${REPO}-${WORKTREE}"},
		})

		require.NoError(t, err)
		assert.Equal(t, "[debug]\nenabled = true\n\n[match]\nstrategy = 'fuzzy'\n\n[worktree]\nsibling_format = '${REPO}-${WORKTREE}'\n", output.String())
	})

	t.Run("should return output write error when writer fails", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})
		runtimeConfig := config.MergeLayerConfigs(config.DefaultLayerConfig())

		err := handler.Handle(failingWriter{err: errors.New("write failed")}, runtimeConfig)

		require.Error(t, err)
		assert.ErrorContains(t, err, "write failed")
	})

	t.Run("should return error when runtime strategy is unresolved", func(t *testing.T) {
		handler := mustNewConfigHandler(t, command.ConfigHandlerDeps{Logger: logger.NewNoop()})

		err := handler.Handle(&bytes.Buffer{}, config.RuntimeConfig{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "unresolved runtime match strategy")
	})
}

func mustNewConfigHandler(t *testing.T, deps command.ConfigHandlerDeps) *command.ConfigHandler {
	t.Helper()

	handler, err := command.NewConfigHandler(deps)
	require.NoError(t, err)

	return handler
}
