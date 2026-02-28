package git

import (
	"errors"

	"github.com/apzelos/zw"
)

type Client struct {
	runner Runner
	logger zw.Logger
}

type Deps struct {
	Runner Runner
	Logger zw.Logger
}

var (
	ErrClientRunnerRequired = errors.New("runner is required")
	ErrClientLoggerRequired = errors.New("logger is required")
)

func New(deps Deps) (*Client, error) {
	if deps.Runner == nil {
		return nil, ErrClientRunnerRequired
	}

	if deps.Logger == nil {
		return nil, ErrClientLoggerRequired
	}

	return &Client{runner: deps.Runner, logger: deps.Logger}, nil
}
