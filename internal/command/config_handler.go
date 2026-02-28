package command

import (
	"errors"
	"fmt"
	"io"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/config"
)

type ConfigHandler struct {
	logger wt.Logger
}

type ConfigHandlerDeps struct {
	Logger wt.Logger
}

var ErrConfigHandlerLoggerRequired = errors.New("logger is required")

func NewConfigHandler(deps ConfigHandlerDeps) (*ConfigHandler, error) {
	if deps.Logger == nil {
		return nil, ErrConfigHandlerLoggerRequired
	}

	return &ConfigHandler{logger: deps.Logger}, nil
}

func (handler *ConfigHandler) Handle(writer io.Writer, runtimeConfig config.RuntimeConfig) error {
	handler.logger.Debug("printing effective runtime config")

	output, err := config.RenderRuntimeConfigTOML(runtimeConfig)
	if err != nil {
		handler.logger.Error("render runtime config output: %v", err)
		return fmt.Errorf("render runtime config output: %w", err)
	}

	_, err = io.WriteString(writer, output)
	if err != nil {
		handler.logger.Error("write runtime config output: %v", err)
		return fmt.Errorf("write runtime config output: %w", err)
	}

	return nil
}
