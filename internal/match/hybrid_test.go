package match_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/apzelos/wt"
	"github.com/apzelos/wt/internal/match"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_HybridMatcher_Match(t *testing.T) {
	t.Run("should return constructor error when matcher dependencies are missing", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			Logger: &captureLogger{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, match.ErrHybridMatchersRequired)
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return constructor error when a matcher dependency is nil", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			Matchers: []match.Matcher{&stubCandidateMatcher{}, nil},
			Logger:   &captureLogger{},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, match.ErrHybridMatcherIndexRequired)
		assert.ErrorContains(t, err, "matcher at index 1 is required")
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			Matchers: []match.Matcher{&stubCandidateMatcher{}},
		})

		require.Error(t, err)
		assert.ErrorIs(t, err, match.ErrHybridMatcherLoggerRequired)
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return context canceled when context is canceled before matching", func(t *testing.T) {
		firstMatcher := &stubCandidateMatcher{}
		secondMatcher := &stubCandidateMatcher{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   &captureLogger{},
		})

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		matches, err := hybridMatcher.Match(ctx, []wt.Candidate{{Display: "main"}}, "main")

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, matches)
		assert.Equal(t, 0, firstMatcher.callCount)
		assert.Equal(t, 0, secondMatcher.callCount)
	})

	t.Run("should return nil when query input is empty", func(t *testing.T) {
		firstMatcher := &stubCandidateMatcher{}
		secondMatcher := &stubCandidateMatcher{}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   capturedLogs,
		})

		matches, err := hybridMatcher.Match(context.Background(), []wt.Candidate{{Display: "main"}}, "")

		require.NoError(t, err)
		assert.Nil(t, matches)
		assert.Equal(t, 0, firstMatcher.callCount)
		assert.Equal(t, 0, secondMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "path=none")
		assert.Contains(t, capturedLogs.debugMessages[0], "reason=empty_query")
	})

	t.Run("should return first matcher results and avoid fallbacks when first matcher returns at least one match", func(t *testing.T) {
		firstMatcherMatches := []wt.Candidate{{Display: "main", Target: "/Users/me/src/main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}}}
		firstMatcher := &stubCandidateMatcher{matches: firstMatcherMatches}
		secondMatcher := &stubCandidateMatcher{matches: []wt.Candidate{{Display: "main-fuzzy", Target: "/Users/me/src/main-fuzzy"}}}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   capturedLogs,
		})

		candidates := []wt.Candidate{
			{Display: "main", Target: "/Users/me/src/main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
			{Display: "maintain", Target: "/Users/me/src/maintain", Terms: []wt.MatchTerm{{Value: "maintain", Source: wt.MatchTermSourceBranch}}},
		}

		matches, err := hybridMatcher.Match(context.Background(), candidates, "main")

		require.NoError(t, err)
		assert.Equal(t, firstMatcherMatches, matches)
		assert.Equal(t, 1, firstMatcher.callCount)
		assert.Equal(t, 0, secondMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "selected_matcher=0")
		assert.Contains(t, capturedLogs.debugMessages[0], "attempted=1")
		assert.Contains(t, capturedLogs.debugMessages[0], "normalized_query=\"main\"")
		assert.Contains(t, capturedLogs.debugMessages[0], "candidates=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "matches=1")
	})

	t.Run("should run fallback matchers when earlier matchers return no matches", func(t *testing.T) {
		firstMatcher := &stubCandidateMatcher{}
		secondMatcherMatches := []wt.Candidate{{Display: "my-feature", Target: "/Users/me/src/my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}}}
		secondMatcher := &stubCandidateMatcher{matches: secondMatcherMatches}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   capturedLogs,
		})

		matches, err := hybridMatcher.Match(context.Background(), []wt.Candidate{
			{Display: "main", Target: "/Users/me/src/main", Terms: []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}},
			{Display: "my-feature", Target: "/Users/me/src/my-feature", Terms: []wt.MatchTerm{{Value: "my-feature", Source: wt.MatchTermSourceBranch}}},
		}, "myf")

		require.NoError(t, err)
		assert.Equal(t, secondMatcherMatches, matches)
		assert.Equal(t, 1, firstMatcher.callCount)
		assert.Equal(t, 1, secondMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "selected_matcher=1")
		assert.Contains(t, capturedLogs.debugMessages[0], "attempted=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "normalized_query=\"myf\"")
		assert.Contains(t, capturedLogs.debugMessages[0], "candidates=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "matches=1")
	})

	t.Run("should return nil when all configured matchers return no matches", func(t *testing.T) {
		firstMatcher := &stubCandidateMatcher{}
		secondMatcher := &stubCandidateMatcher{}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   capturedLogs,
		})

		matches, err := hybridMatcher.Match(context.Background(), []wt.Candidate{{Display: "main"}}, "feature")

		require.NoError(t, err)
		assert.Nil(t, matches)
		assert.Equal(t, 1, firstMatcher.callCount)
		assert.Equal(t, 1, secondMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "selected_matcher=none")
		assert.Contains(t, capturedLogs.debugMessages[0], "attempted=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "reason=no_match")
	})

	t.Run("should return first matcher errors", func(t *testing.T) {
		expectedError := errors.New("first matcher failed")
		firstMatcher := &stubCandidateMatcher{err: expectedError}
		secondMatcher := &stubCandidateMatcher{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   &captureLogger{},
		})

		matches, err := hybridMatcher.Match(context.Background(), []wt.Candidate{{Display: "main"}}, "main")

		require.Error(t, err)
		assert.ErrorIs(t, err, expectedError)
		assert.Nil(t, matches)
		assert.Equal(t, 1, firstMatcher.callCount)
		assert.Equal(t, 0, secondMatcher.callCount)
	})

	t.Run("should return fallback matcher errors after previous matcher misses", func(t *testing.T) {
		expectedError := errors.New("fallback matcher failed")
		firstMatcher := &stubCandidateMatcher{}
		secondMatcher := &stubCandidateMatcher{err: expectedError}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			Matchers: []match.Matcher{firstMatcher, secondMatcher},
			Logger:   &captureLogger{},
		})

		matches, err := hybridMatcher.Match(context.Background(), []wt.Candidate{{Display: "main"}}, "ma")

		require.Error(t, err)
		assert.ErrorIs(t, err, expectedError)
		assert.Nil(t, matches)
		assert.Equal(t, 1, firstMatcher.callCount)
		assert.Equal(t, 1, secondMatcher.callCount)
	})
}

type stubCandidateMatcher struct {
	matches   []wt.Candidate
	err       error
	callCount int
}

func (stub *stubCandidateMatcher) Match(_ context.Context, _ []wt.Candidate, _ string) ([]wt.Candidate, error) {
	stub.callCount++

	if stub.err != nil {
		return nil, stub.err
	}

	return stub.matches, nil
}

type captureLogger struct {
	debugMessages []string
	errorMessages []string
}

func (logger *captureLogger) Debug(format string, args ...any) {
	logger.debugMessages = append(logger.debugMessages, fmt.Sprintf(format, args...))
}

func (logger *captureLogger) Error(format string, args ...any) {
	logger.errorMessages = append(logger.errorMessages, fmt.Sprintf(format, args...))
}

func mustNewHybridMatcher(t *testing.T, deps match.HybridMatcherDeps) *match.HybridMatcher {
	t.Helper()

	hybridMatcher, err := match.NewHybridMatcher(deps)
	require.NoError(t, err)

	return hybridMatcher
}
