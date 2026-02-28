package git

import (
	"errors"

	"github.com/apzelos/wt"
)

type Client struct {
	runner Runner
	logger wt.Logger
}

type Deps struct {
	Runner Runner
	Logger wt.Logger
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
