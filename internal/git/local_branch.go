package git

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/apzelos/zw"
)

func (client *Client) ListLocalBranches(ctx context.Context) ([]zw.Candidate, error) {
	commandArgs := []string{"for-each-ref", "--format=%(refname)", "refs/heads"}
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
		branchName := normalizeLocalBranchName(scanner.Text())
		if branchName == "" {
			continue
		}

		candidate := zw.Candidate{
			Type:         zw.CandidateTypeLocalBranch,
			Display:      branchName,
			Target:       branchName,
			CollisionKey: branchName,
		}

		candidate.AddTerm(zw.MatchTerm{Value: branchName, Source: zw.MatchTermSourceBranch})

		candidates = append(candidates, candidate)
	}

	if err := scanner.Err(); err != nil {
		client.logger.Error("parse local branches: %v", err)
		return nil, fmt.Errorf("scan local branches: %w", err)
	}

	client.logger.Debug("resolved %d local branch candidates", len(candidates))

	return candidates, nil
}
