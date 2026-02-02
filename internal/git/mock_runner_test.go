package git_test

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type MockRunner struct {
	mock.Mock
}

func (mock *MockRunner) Run(ctx context.Context, runArgs ...string) ([]byte, []byte, error) {
	args := mock.Called(ctx, runArgs)
	return []byte(args.String(0)), []byte(args.String(1)), args.Error(2)
}
