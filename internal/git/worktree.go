package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrMalformedWorktreePorcelain = errors.New("malformed git worktree porcelain output")
)

func (client *Client) ListWorktrees(ctx context.Context) ([]Worktree, error) {
	stdout, stderr, err := client.runner.Run(ctx, "worktree", "list", "--porcelain")
	if err != nil {
		// TODO: map CommandError to more useful errors
		return nil, err
	}

	// TODO: if `--debug` print stderr if not empty
	_ = stderr

	worktreeList, err := parseWorktreeListPorcelain(stdout)
	if err != nil {
		return nil, err
	}

	return worktreeList, nil
}

type Worktree struct {
	Path   string
	Branch string
}

func parseWorktreeListPorcelain(data []byte) ([]Worktree, error) {
	list := make([]Worktree, 0, bytes.Count(data, []byte("\nworktree ")))

	scanner := bufio.NewScanner(bytes.NewReader(data))

	var current *Worktree
	flush := func() error {
		if current == nil {
			return nil
		}
		if strings.TrimSpace(current.Path) == "" {
			return fmt.Errorf("%w: missing worktree path", ErrMalformedWorktreePorcelain)
		}
		list = append(list, *current)
		current = nil
		return nil
	}

	for scanner.Scan() {
		line := scanner.Text()

		// Worktree records are separated by blank lines.
		if line == "" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}

		key, value, _ := strings.Cut(line, " ")
		switch key {
		case "worktree":
			// Woktree records start with "worktree /path/to/worktree
			if err := flush(); err != nil {
				return nil, err
			}

			current = &Worktree{}
			current.Path = value
		case "branch":
			if current == nil {
				return nil, fmt.Errorf("%w: branch line before worktree line", ErrMalformedWorktreePorcelain)
			}

			current.Branch = value
		default:
			// Ignore unknown keys for forward compatibility.
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Handle output without trailing new line
	if err := flush(); err != nil {
		return nil, err
	}

	return list, nil
}
