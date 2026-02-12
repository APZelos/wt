package git

import "errors"

type Client struct {
	runner Runner
}

type Deps struct {
	Runner Runner
}

func New(deps Deps) (*Client, error) {
	if deps.Runner == nil {
		return nil, errors.New("runner is required")
	}

	return &Client{runner: deps.Runner}, nil
}
