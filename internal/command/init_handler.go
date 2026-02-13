package command

import (
	"errors"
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

func NewInitHandler(deps InitHandlerDeps) (*InitHandler, error) {
	if deps.Logger == nil {
		return nil, errors.New("logger is required")
	}

	return &InitHandler{logger: deps.Logger}, nil
}

func (handler *InitHandler) Handle(writer io.Writer, shellInput string) error {
	targetShell := normalizeInitShellInput(shellInput)
	handler.logger.Debug("rendering init script for shell: %s", targetShell)

	script, err := shell.RenderInitScript(targetShell)
	if err != nil {
		handler.logger.Error("render init script for shell %q: %v", targetShell, err)
		return err
	}

	_, err = io.WriteString(writer, script)
	if err != nil {
		handler.logger.Error("write init script output: %v", err)
		return err
	}

	handler.logger.Debug("rendered init script for shell: %s", targetShell)

	return nil
}

func normalizeInitShellInput(input string) shell.Shell {
	return shell.Shell(strings.ToLower(strings.TrimSpace(input)))
}
