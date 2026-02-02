package git

import "errors"

var ErrRunnerNotProvided = errors.New("runner not provided")

type Client struct {
	runner Runner
}

func New(opts ...Option) *Client {
	client := &Client{}

	for _, opt := range opts {
		opt(client)
	}

	if client.runner == nil {
		client.runner = &ExecRunner{}
	}

	return client
}

type Option func(*Client)

func WithRunner(runner Runner) Option {
	return func(client *Client) {
		client.runner = runner
	}
}
