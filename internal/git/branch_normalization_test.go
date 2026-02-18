package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NormalizeLocalBranchName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "should strip refs heads prefix",
			input: "refs/heads/main",
			want:  "main",
		},
		{
			name:  "should trim whitespace around branch reference",
			input: "  refs/heads/feature/login  ",
			want:  "feature/login",
		},
		{
			name:  "should keep non reference input as pass through",
			input: "  main  ",
			want:  "main",
		},
		{
			name:  "should keep remote reference unchanged",
			input: "refs/remotes/origin/main",
			want:  "refs/remotes/origin/main",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := normalizeLocalBranchName(testCase.input)
			assert.Equal(t, testCase.want, got)
		})
	}
}
