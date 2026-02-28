package wt_test

import (
	"testing"

	"github.com/apzelos/wt"
	"github.com/stretchr/testify/assert"
)

func Test_Candidate_AddTerm(t *testing.T) {
	t.Run("should append term when value is unique", func(t *testing.T) {
		candidate := wt.Candidate{}

		candidate.AddTerm(wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceBranch})

		assert.Equal(t, []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}, candidate.Terms)
	})

	t.Run("should ignore term when value already exists", func(t *testing.T) {
		candidate := wt.Candidate{}

		candidate.AddTerm(wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceBranch})
		candidate.AddTerm(wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceDirectory})

		assert.Equal(t, []wt.MatchTerm{{Value: "main", Source: wt.MatchTermSourceBranch}}, candidate.Terms)
	})

	t.Run("should ignore term when value is empty", func(t *testing.T) {
		candidate := wt.Candidate{}

		candidate.AddTerm(wt.MatchTerm{Value: "", Source: wt.MatchTermSourceBranch})

		assert.Empty(t, candidate.Terms)
	})

	t.Run("should keep differently normalized values distinct when caller does not normalize", func(t *testing.T) {
		candidate := wt.Candidate{}

		candidate.AddTerm(wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceBranch})
		candidate.AddTerm(wt.MatchTerm{Value: "Main", Source: wt.MatchTermSourceDirectory})

		assert.Equal(
			t,
			[]wt.MatchTerm{
				{Value: "main", Source: wt.MatchTermSourceBranch},
				{Value: "Main", Source: wt.MatchTermSourceDirectory},
			},
			candidate.Terms,
		)
	})
}

func Test_Candidate_AddTerms(t *testing.T) {
	t.Run("should append unique terms and skip duplicates while preserving order", func(t *testing.T) {
		candidate := wt.Candidate{}

		candidate.AddTerms(
			wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceBranch},
			wt.MatchTerm{Value: "review", Source: wt.MatchTermSourceDirectory},
			wt.MatchTerm{Value: "main", Source: wt.MatchTermSourceDirectory},
		)

		assert.Equal(
			t,
			[]wt.MatchTerm{
				{Value: "main", Source: wt.MatchTermSourceBranch},
				{Value: "review", Source: wt.MatchTermSourceDirectory},
			},
			candidate.Terms,
		)
	})
}
