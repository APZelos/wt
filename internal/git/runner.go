package git

import "context"

type Runner interface {
	Run(ctx context.Context, args ...string) (stdout, stderr []byte, err error)
}
