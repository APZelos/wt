package logger_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/logger"
)

func Test_NoopLogger(t *testing.T) {
	t.Run("should satisfy the Logger interface", func(t *testing.T) {
		var _ wt.Logger = logger.NewNoop()
	})
}
