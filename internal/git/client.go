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

func New(deps Deps) (*Client, error) {
	if deps.Runner == nil {
		return nil, errors.New("runner is required")
	}

	if deps.Logger == nil {
		return nil, errors.New("logger is required")
	}

	return &Client{runner: deps.Runner, logger: deps.Logger}, nil
}
