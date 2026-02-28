package command

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/shell"
)

type InitHandler struct {
	logger zw.Logger
}

type InitHandlerDeps struct {
	Logger zw.Logger
}

var ErrInitHandlerLoggerRequired = errors.New("logger is required")

func NewInitHandler(deps InitHandlerDeps) (*InitHandler, error) {
	if deps.Logger == nil {
		return nil, ErrInitHandlerLoggerRequired
	}

	return &InitHandler{logger: deps.Logger}, nil
}

func (handler *InitHandler) Handle(writer io.Writer, shellInput string) error {
	targetShell := normalizeInitShellInput(shellInput)
	handler.logger.Debug("rendering init script for shell: %s", targetShell)

	script, err := shell.RenderInitScript(targetShell)
	if err != nil {
		handler.logger.Error("render init script for shell %q: %v", targetShell, err)
		return fmt.Errorf("render init script for shell %q: %w", targetShell, err)
	}

	_, err = io.WriteString(writer, script)
	if err != nil {
		handler.logger.Error("write init script output: %v", err)
		return fmt.Errorf("write init script output: %w", err)
	}

	handler.logger.Debug("rendered init script for shell: %s", targetShell)

	return nil
}

func normalizeInitShellInput(input string) shell.Shell {
	return shell.Shell(strings.ToLower(strings.TrimSpace(input)))
}
