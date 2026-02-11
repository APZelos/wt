package zw

type CandidateType string

const (
	CandidateTypeWorktree CandidateType = "worktree"
)

type Candidate struct {
	Type CandidateType
	Name string
	Ref  string
}
