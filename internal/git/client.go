package git

import (
	"errors"
	"strings"

	"github.com/apzelos/wt"
)

type Client struct {
	runner        Runner
	logger        wt.Logger
	siblingFormat string
	subdirDir     string
	slugify       bool
}

type Deps struct {
	Runner Runner
	Logger wt.Logger
}

type Options struct {
	SiblingFormat string
	SubdirDir     string
	Slugify       bool
}

var (
	ErrClientRunnerRequired = errors.New("runner is required")
	ErrClientLoggerRequired = errors.New("logger is required")
)

func New(deps Deps, options Options) (*Client, error) {
	if deps.Runner == nil {
		return nil, ErrClientRunnerRequired
	}

	if deps.Logger == nil {
		return nil, ErrClientLoggerRequired
	}

	return &Client{
		runner:        deps.Runner,
		logger:        deps.Logger,
		siblingFormat: strings.TrimSpace(options.SiblingFormat),
		subdirDir:     strings.TrimSpace(options.SubdirDir),
		slugify:       options.Slugify,
	}, nil
}
