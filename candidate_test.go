package zw_test

import (
	"testing"

	"github.com/apzelos/zw"
	"github.com/stretchr/testify/assert"
)

func Test_Candidate_AddTerm(t *testing.T) {
	t.Run("should append term when value is unique", func(t *testing.T) {
		candidate := zw.Candidate{}

		candidate.AddTerm(zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceBranch})

		assert.Equal(t, []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}, candidate.Terms)
	})

	t.Run("should ignore term when value already exists", func(t *testing.T) {
		candidate := zw.Candidate{}

		candidate.AddTerm(zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceBranch})
		candidate.AddTerm(zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceDirectory})

		assert.Equal(t, []zw.MatchTerm{{Value: "main", Source: zw.MatchTermSourceBranch}}, candidate.Terms)
	})

	t.Run("should ignore term when value is empty", func(t *testing.T) {
		candidate := zw.Candidate{}

		candidate.AddTerm(zw.MatchTerm{Value: "", Source: zw.MatchTermSourceBranch})

		assert.Empty(t, candidate.Terms)
	})

	t.Run("should keep differently normalized values distinct when caller does not normalize", func(t *testing.T) {
		candidate := zw.Candidate{}

		candidate.AddTerm(zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceBranch})
		candidate.AddTerm(zw.MatchTerm{Value: "Main", Source: zw.MatchTermSourceDirectory})

		assert.Equal(
			t,
			[]zw.MatchTerm{
				{Value: "main", Source: zw.MatchTermSourceBranch},
				{Value: "Main", Source: zw.MatchTermSourceDirectory},
			},
			candidate.Terms,
		)
	})
}

func Test_Candidate_AddTerms(t *testing.T) {
	t.Run("should append unique terms and skip duplicates while preserving order", func(t *testing.T) {
		candidate := zw.Candidate{}

		candidate.AddTerms(
			zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceBranch},
			zw.MatchTerm{Value: "review", Source: zw.MatchTermSourceDirectory},
			zw.MatchTerm{Value: "main", Source: zw.MatchTermSourceDirectory},
		)

		assert.Equal(
			t,
			[]zw.MatchTerm{
				{Value: "main", Source: zw.MatchTermSourceBranch},
				{Value: "review", Source: zw.MatchTermSourceDirectory},
			},
			candidate.Terms,
		)
	})
}
