package match_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/apzelos/zw"
	"github.com/apzelos/zw/internal/match"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_HybridMatcher_Match(t *testing.T) {
	t.Run("should return constructor error when exact matcher dependency is missing", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			FuzzyMatcher: &stubCandidateMatcher{},
			Logger:       &captureLogger{},
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, "exact matcher is required")
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return constructor error when fuzzy matcher dependency is missing", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			ExactMatcher: &stubCandidateMatcher{},
			Logger:       &captureLogger{},
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, "fuzzy matcher is required")
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return constructor error when logger dependency is missing", func(t *testing.T) {
		hybridMatcher, err := match.NewHybridMatcher(match.HybridMatcherDeps{
			ExactMatcher: &stubCandidateMatcher{},
			FuzzyMatcher: &stubCandidateMatcher{},
		})

		require.Error(t, err)
		assert.ErrorContains(t, err, "logger is required")
		assert.Nil(t, hybridMatcher)
	})

	t.Run("should return context canceled when context is canceled before matching", func(t *testing.T) {
		exactMatcher := &stubCandidateMatcher{}
		fuzzyMatcher := &stubCandidateMatcher{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       &captureLogger{},
		})

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		matches, err := hybridMatcher.Match(ctx, []zw.Candidate{{Display: "main"}}, "main")

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
		assert.Nil(t, matches)
		assert.Equal(t, 0, exactMatcher.callCount)
		assert.Equal(t, 0, fuzzyMatcher.callCount)
	})

	t.Run("should return nil when query input is empty", func(t *testing.T) {
		exactMatcher := &stubCandidateMatcher{}
		fuzzyMatcher := &stubCandidateMatcher{}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       capturedLogs,
		})

		matches, err := hybridMatcher.Match(context.Background(), []zw.Candidate{{Display: "main"}}, "")

		require.NoError(t, err)
		assert.Nil(t, matches)
		assert.Equal(t, 0, exactMatcher.callCount)
		assert.Equal(t, 0, fuzzyMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "path=none")
		assert.Contains(t, capturedLogs.debugMessages[0], "reason=empty_query")
	})

	t.Run("should return exact matches and avoid fuzzy fallback when exact returns at least one match", func(t *testing.T) {
		exactMatches := []zw.Candidate{{Display: "main", Target: "/Users/me/src/main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}}}
		exactMatcher := &stubCandidateMatcher{matches: exactMatches}
		fuzzyMatcher := &stubCandidateMatcher{matches: []zw.Candidate{{Display: "main-fuzzy", Target: "/Users/me/src/main-fuzzy"}}}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       capturedLogs,
		})

		candidates := []zw.Candidate{
			{Display: "main", Target: "/Users/me/src/main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
			{Display: "maintain", Target: "/Users/me/src/maintain", Terms: []zw.MatchTerm{{Value: "maintain", Source: zw.MatchTermSourceBranch}}},
		}

		matches, err := hybridMatcher.Match(context.Background(), candidates, "main")

		require.NoError(t, err)
		assert.Equal(t, exactMatches, matches)
		assert.Equal(t, 1, exactMatcher.callCount)
		assert.Equal(t, 0, fuzzyMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "path=exact")
		assert.Contains(t, capturedLogs.debugMessages[0], "normalized_query=\"main\"")
		assert.Contains(t, capturedLogs.debugMessages[0], "candidates=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "matches=1")
	})

	t.Run("should run fuzzy fallback when exact returns no matches", func(t *testing.T) {
		exactMatcher := &stubCandidateMatcher{}
		fuzzyMatches := []zw.Candidate{{Display: "my-feature", Target: "/Users/me/src/my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}}}
		fuzzyMatcher := &stubCandidateMatcher{matches: fuzzyMatches}
		capturedLogs := &captureLogger{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       capturedLogs,
		})

		matches, err := hybridMatcher.Match(context.Background(), []zw.Candidate{
			{Display: "main", Target: "/Users/me/src/main", Terms: []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}},
			{Display: "my-feature", Target: "/Users/me/src/my-feature", Terms: []zw.MatchTerm{{Value: "my-feature", Source: zw.MatchTermSourceBranch}}},
		}, "myf")

		require.NoError(t, err)
		assert.Equal(t, fuzzyMatches, matches)
		assert.Equal(t, 1, exactMatcher.callCount)
		assert.Equal(t, 1, fuzzyMatcher.callCount)
		require.Len(t, capturedLogs.debugMessages, 1)
		assert.Contains(t, capturedLogs.debugMessages[0], "path=exact->fuzzy")
		assert.Contains(t, capturedLogs.debugMessages[0], "normalized_query=\"myf\"")
		assert.Contains(t, capturedLogs.debugMessages[0], "candidates=2")
		assert.Contains(t, capturedLogs.debugMessages[0], "matches=1")
	})

	t.Run("should return exact matcher errors", func(t *testing.T) {
		expectedError := errors.New("exact matcher failed")
		exactMatcher := &stubCandidateMatcher{err: expectedError}
		fuzzyMatcher := &stubCandidateMatcher{}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       &captureLogger{},
		})

		matches, err := hybridMatcher.Match(context.Background(), []zw.Candidate{{Display: "main"}}, "main")

		require.Error(t, err)
		assert.ErrorIs(t, err, expectedError)
		assert.Nil(t, matches)
		assert.Equal(t, 1, exactMatcher.callCount)
		assert.Equal(t, 0, fuzzyMatcher.callCount)
	})

	t.Run("should return fuzzy matcher errors after exact miss", func(t *testing.T) {
		expectedError := errors.New("fuzzy matcher failed")
		exactMatcher := &stubCandidateMatcher{}
		fuzzyMatcher := &stubCandidateMatcher{err: expectedError}

		hybridMatcher := mustNewHybridMatcher(t, match.HybridMatcherDeps{
			ExactMatcher: exactMatcher,
			FuzzyMatcher: fuzzyMatcher,
			Logger:       &captureLogger{},
		})

		matches, err := hybridMatcher.Match(context.Background(), []zw.Candidate{{Display: "main"}}, "ma")

		require.Error(t, err)
		assert.ErrorIs(t, err, expectedError)
		assert.Nil(t, matches)
		assert.Equal(t, 1, exactMatcher.callCount)
		assert.Equal(t, 1, fuzzyMatcher.callCount)
	})
}

type stubCandidateMatcher struct {
	matches   []zw.Candidate
	err       error
	callCount int
}

func (stub *stubCandidateMatcher) Match(_ context.Context, _ []zw.Candidate, _ string) ([]zw.Candidate, error) {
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
