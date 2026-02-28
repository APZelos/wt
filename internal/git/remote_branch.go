package git

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
)

func (client *Client) ListRemoteBranches(ctx context.Context) ([]zw.Candidate, error) {
	commandArgs := []string{"for-each-ref", "--format=%(refname)", "refs/remotes"}
	commandSummary := strings.Join(commandArgs, " ")

	client.logger.Debug("running git command: git %s", commandSummary)

	stdout, stderr, err := client.runner.Run(ctx, commandArgs...)

	stderrOutput := strings.TrimSpace(string(stderr))
	if stderrOutput != "" {
		client.logger.Debug("git for-each-ref stderr: %s", stderrOutput)
	}

	if err != nil {
		client.logger.Error("git command failed: git %s: %v", commandSummary, err)
		return nil, fmt.Errorf("run git %s: %w", commandSummary, err)
	}

	candidates := make([]zw.Candidate, 0, bytes.Count(stdout, []byte("\n"))+1)
	scanner := bufio.NewScanner(bytes.NewReader(stdout))

	for scanner.Scan() {
		remoteBranchName := normalizeRemoteBranchName(scanner.Text())
		if remoteBranchName == "" {
			continue
		}

		if isRemoteBranchSymbolicRef(remoteBranchName) {
			continue
		}

		candidate := zw.Candidate{
			Type:         zw.CandidateTypeRemoteBranch,
			Display:      remoteBranchName,
			Target:       remoteBranchName,
			CollisionKey: branchNameWithoutRemote(remoteBranchName),
		}

		candidate.AddTerms(
			zw.MatchTerm{Value: remoteBranchName, Source: zw.MatchTermSourceBranch},
			zw.MatchTerm{Value: branchNameWithoutRemote(remoteBranchName), Source: zw.MatchTermSourceBranch},
		)

		candidates = append(candidates, candidate)
	}

	if err := scanner.Err(); err != nil {
		client.logger.Error("parse remote branches: %v", err)
		return nil, fmt.Errorf("scan remote branches: %w", err)
	}

	client.logger.Debug("resolved %d remote branch candidates", len(candidates))

	return candidates, nil
}
