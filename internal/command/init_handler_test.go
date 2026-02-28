package command_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/apzelos/wt/internal/command"
	"github.com/apzelos/wt/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_InitHandler(t *testing.T) {
	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		handler, err := command.NewInitHandler(command.InitHandlerDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrInitHandlerLoggerRequired)
		assert.Nil(t, handler)
	})

	t.Run("should write script to output for zsh shell", func(t *testing.T) {
		handler := mustNewInitHandler(t, command.InitHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, "zsh")

		require.NoError(t, err)
		assert.Contains(t, output.String(), "wt() {")
		assert.Contains(t, output.String(), "command wt \"$@\"")
	})

	t.Run("should normalize shell input before rendering script", func(t *testing.T) {
		handler := mustNewInitHandler(t, command.InitHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, "  ZSH  ")

		require.NoError(t, err)
		assert.Contains(t, output.String(), "wt() {")
		assert.Contains(t, output.String(), "command wt \"$@\"")
	})

	t.Run("should return unsupported shell error for unknown shell", func(t *testing.T) {
		handler := mustNewInitHandler(t, command.InitHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output, "fish")

		require.Error(t, err)
		assert.ErrorContains(t, err, `unsupported shell "fish" (supported: zsh)`)
		assert.Empty(t, output.String())
	})

	t.Run("should return output write error when writer fails", func(t *testing.T) {
		handler := mustNewInitHandler(t, command.InitHandlerDeps{Logger: logger.NewNoop()})

		err := handler.Handle(failingWriter{err: errors.New("write failed")}, "zsh")

		require.Error(t, err)
		assert.ErrorContains(t, err, "write failed")
	})
}

func mustNewInitHandler(t *testing.T, deps command.InitHandlerDeps) *command.InitHandler {
	t.Helper()

	handler, err := command.NewInitHandler(deps)
	require.NoError(t, err)

	return handler
}
