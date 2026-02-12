package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FileLogger struct {
	file *os.File
	mu   sync.Mutex
}

func DefaultPath() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "zw", "debug.log"), nil
	}

	home := os.Getenv("HOME")
	if home == "" {
		return "", errors.New("neither $XDG_STATE_HOME nor $HOME is set")
	}

	return filepath.Join(home, ".local", "state", "zw", "debug.log"), nil
}

func New(path string) (*FileLogger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("creating log directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("opening log file: %w", err)
	}

	separator := fmt.Sprintf("================== zw session %s ==================\n", time.Now().UTC().Format(time.RFC3339))
	if _, err := file.WriteString(separator); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("writing session separator: %w", err)
	}

	return &FileLogger{file: file}, nil
}

func (logger *FileLogger) Debug(format string, args ...any) {
	logger.write("DEBUG", format, args...)
}

func (logger *FileLogger) Error(format string, args ...any) {
	logger.write("ERROR", format, args...)
}

func (logger *FileLogger) Close() error {
	return logger.file.Close()
}

func (logger *FileLogger) write(level string, format string, args ...any) {
	logger.mu.Lock()
	defer logger.mu.Unlock()

	msg := fmt.Sprintf(format, args...)
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	_, _ = fmt.Fprintf(logger.file, "%s [%s] %s\n", timestamp, level, msg)
}
