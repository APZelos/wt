package command

import (
	"errors"
	"fmt"
	"io"

	"github.com/apzelos/zw"
)

var ErrVersionHandlerLoggerRequired = errors.New("logger is required")

// Version is set at build time via ldflags.
var Version = "dev"

type VersionHandler struct {
	logger zw.Logger
}

type VersionHandlerDeps struct {
	Logger zw.Logger
}

func NewVersionHandler(deps VersionHandlerDeps) (*VersionHandler, error) {
	if deps.Logger == nil {
		return nil, ErrVersionHandlerLoggerRequired
	}

	return &VersionHandler{logger: deps.Logger}, nil
}

func (handler *VersionHandler) Handle(writer io.Writer) error {
	handler.logger.Debug("printing version: %s", Version)

	_, err := fmt.Fprintf(writer, "zw %s\n", Version)
	if err != nil {
		handler.logger.Error("write version output: %v", err)
		return fmt.Errorf("write version output: %w", err)
	}

	return nil
}
