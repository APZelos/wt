package wt

type CandidateType string

const (
	CandidateTypeWorktree     CandidateType = "worktree"
	CandidateTypeLocalBranch  CandidateType = "local_branch"
	CandidateTypeRemoteBranch CandidateType = "remote_branch"
)

type MatchTermSource string

const (
	MatchTermSourceBranch    MatchTermSource = "branch"
	MatchTermSourceDirectory MatchTermSource = "directory"
)

type MatchTerm struct {
	Value  string
	Source MatchTermSource
}

type Candidate struct {
	Type         CandidateType
	Display      string
	Target       string
	CollisionKey string
	Score        int
	Terms        []MatchTerm
}

func (candidate *Candidate) AddTerm(term MatchTerm) {
	if term.Value == "" {
		return
	}

	for _, existingTerm := range candidate.Terms {
		if existingTerm.Value == term.Value {
			return
		}
	}

	candidate.Terms = append(candidate.Terms, term)
}

func (candidate *Candidate) AddTerms(terms ...MatchTerm) {
	for _, term := range terms {
		candidate.AddTerm(term)
	}
}
