package logger

type NoopLogger struct{}

func NewNoop() *NoopLogger {
	return &NoopLogger{}
}

func (noop *NoopLogger) Debug(string, ...any) {}

func (noop *NoopLogger) Error(string, ...any) {}
