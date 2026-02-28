package command_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/apzelos/zw/internal/command"
	"github.com/apzelos/zw/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_VersionHandler(t *testing.T) {
	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		handler, err := command.NewVersionHandler(command.VersionHandlerDeps{})

		require.Error(t, err)
		assert.ErrorIs(t, err, command.ErrVersionHandlerLoggerRequired)
		assert.Nil(t, handler)
	})

	t.Run("should write version information to output", func(t *testing.T) {
		handler := mustNewVersionHandler(t, command.VersionHandlerDeps{Logger: logger.NewNoop()})

		var output bytes.Buffer
		err := handler.Handle(&output)

		require.NoError(t, err)
		assert.Equal(t, "zw "+command.Version+"\n", output.String())
	})

	t.Run("should return output write error when writer fails", func(t *testing.T) {
		handler := mustNewVersionHandler(t, command.VersionHandlerDeps{Logger: logger.NewNoop()})

		err := handler.Handle(failingWriter{err: errors.New("write failed")})

		require.Error(t, err)
		assert.ErrorContains(t, err, "write failed")
	})
}

func mustNewVersionHandler(t *testing.T, deps command.VersionHandlerDeps) *command.VersionHandler {
	t.Helper()

	handler, err := command.NewVersionHandler(deps)
	require.NoError(t, err)

	return handler
}
