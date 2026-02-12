package zw

// Logger is defined in the root package rather than at each consumer because it
// is a cross-cutting concern: every service would declare the same two-method
// interface. Duplicating it adds noise without improving decoupling.
type Logger interface {
	Debug(format string, args ...any)
	Error(format string, args ...any)
}
