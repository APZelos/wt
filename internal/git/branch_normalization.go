package git

import "strings"

const (
	localBranchReferencePrefix  = "refs/heads/"
)

func normalizeLocalBranchName(branchReference string) string {
	return normalizeBranchReference(branchReference, localBranchReferencePrefix)
}

func normalizeBranchReference(branchReference string, referencePrefix string) string {
	normalizedReference := normalizeBranchName(branchReference)
	normalizedReference = strings.TrimPrefix(normalizedReference, referencePrefix)

	return normalizeBranchName(normalizedReference)
}

func normalizeBranchName(branchName string) string {
	return strings.TrimSpace(branchName)
}
