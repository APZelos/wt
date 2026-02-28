package main

import (
	"errors"

	"github.com/spf13/cobra"
)

type versionCommandHandler func(cmd *cobra.Command) error

var ErrVersionHandlerRequired = errors.New("version handler is required")

func newVersionCommand(handle versionCommandHandler) (*cobra.Command, error) {
	if handle == nil {
		return nil, ErrVersionHandlerRequired
	}

	return &cobra.Command{
		Use:           "version",
		Short:         "Print version information",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return handle(cmd)
		},
	}, nil
}
