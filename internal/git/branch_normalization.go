package git

import "strings"

const (
	localBranchReferencePrefix  = "refs/heads/"
	remoteBranchReferencePrefix = "refs/remotes/"
	symbolicRemoteBranchName    = "HEAD"
)

func normalizeLocalBranchName(branchReference string) string {
	return normalizeBranchReference(branchReference, localBranchReferencePrefix)
}

func normalizeRemoteBranchName(branchReference string) string {
	return normalizeBranchReference(branchReference, remoteBranchReferencePrefix)
}

func branchNameWithoutRemote(branchName string) string {
	normalizedBranchName := normalizeBranchName(branchName)
	_, branchNameWithoutRemote, hasRemoteName := strings.Cut(normalizedBranchName, "/")
	if !hasRemoteName {
		return normalizedBranchName
	}

	return normalizeBranchName(branchNameWithoutRemote)
}

func isRemoteBranchSymbolicRef(branchName string) bool {
	normalizedBranchName := normalizeBranchName(branchName)
	_, remoteBranchName, hasRemoteName := strings.Cut(normalizedBranchName, "/")
	if !hasRemoteName {
		return false
	}

	return remoteBranchName == symbolicRemoteBranchName
}

func normalizeBranchReference(branchReference string, referencePrefix string) string {
	normalizedReference := normalizeBranchName(branchReference)
	normalizedReference = strings.TrimPrefix(normalizedReference, referencePrefix)

	return normalizeBranchName(normalizedReference)
}

func normalizeBranchName(branchName string) string {
	return strings.TrimSpace(branchName)
}
