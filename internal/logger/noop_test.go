package logger_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/logger"
)

func Test_NoopLogger(t *testing.T) {
	t.Run("should satisfy the Logger interface", func(t *testing.T) {
		var _ zw.Logger = logger.NewNoop()
	})
}
