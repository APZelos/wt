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

func Test_NormalizeRemoteBranchName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "should strip refs remotes prefix",
			input: "refs/remotes/origin/main",
			want:  "origin/main",
		},
		{
			name:  "should trim whitespace around remote reference",
			input: "  refs/remotes/upstream/feature/login  ",
			want:  "upstream/feature/login",
		},
		{
			name:  "should keep non reference input as pass through",
			input: "  origin/main  ",
			want:  "origin/main",
		},
		{
			name:  "should preserve symbolic remote refs for filtering in later steps",
			input: "refs/remotes/origin/HEAD",
			want:  "origin/HEAD",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := normalizeRemoteBranchName(testCase.input)
			assert.Equal(t, testCase.want, got)
		})
	}
}

func Test_BranchNameWithoutRemote(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "should strip remote name prefix",
			input: "origin/main",
			want:  "main",
		},
		{
			name:  "should keep branch path segments",
			input: "upstream/feature/login",
			want:  "feature/login",
		},
		{
			name:  "should trim whitespace around remote branch name",
			input: "  origin/release/2026-02  ",
			want:  "release/2026-02",
		},
		{
			name:  "should keep input unchanged when no remote qualifier exists",
			input: "main",
			want:  "main",
		},
		{
			name:  "should return empty when branch part is missing",
			input: "origin/",
			want:  "",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := branchNameWithoutRemote(testCase.input)
			assert.Equal(t, testCase.want, got)
		})
	}
}

func Test_IsRemoteBranchSymbolicRef(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "should identify symbolic ref with explicit remote",
			input: "origin/HEAD",
			want:  true,
		},
		{
			name:  "should trim whitespace before symbolic check",
			input: "  upstream/HEAD  ",
			want:  true,
		},
		{
			name:  "should return false for regular remote branch",
			input: "origin/main",
			want:  false,
		},
		{
			name:  "should return false for branch names that only start with head",
			input: "origin/HEAD-upgrade",
			want:  false,
		},
		{
			name:  "should return false when remote qualifier is missing",
			input: "HEAD",
			want:  false,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := isRemoteBranchSymbolicRef(testCase.input)
			assert.Equal(t, testCase.want, got)
		})
	}
}
