/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package local

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/gitops/common"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

type Client interface {
	RecentChanges(ctx context.Context, query common.Query) ([]common.Change, error)
}

type GitClient struct {
	binary          string
	includeDiffStat bool
}

type GitClientOptions struct {
	Binary          string
	IncludeDiffStat bool
}

func NewGitClient(options GitClientOptions) *GitClient {
	binary := validation.CleanString(options.Binary)
	if binary == "" {
		binary = "git"
	}
	return &GitClient{
		binary:          binary,
		includeDiffStat: options.IncludeDiffStat,
	}
}

func (c *GitClient) RecentChanges(ctx context.Context, query common.Query) ([]common.Change, error) {
	repoPath := validation.CleanString(query.RepoPath)
	if repoPath == "" {
		return nil, fmt.Errorf("gitops repo path is required")
	}
	maxCommits := query.MaxCommits
	if maxCommits <= 0 {
		maxCommits = 20
	}
	since := query.Since
	if since <= 0 {
		since = 24 * time.Hour
	}

	args := []string{
		"-C", repoPath,
		"log",
		"--since", fmt.Sprintf("%d seconds ago", int(since.Seconds())),
		"--max-count", strconv.Itoa(maxCommits),
		"--date", "iso-strict",
		"--format=%H%x1f%an%x1f%aI%x1f%s",
		"--name-only",
	}
	output, err := exec.CommandContext(ctx, c.binary, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("git log recent changes: %w", err)
	}

	changes, err := parseLogOutput(string(output))
	if err != nil {
		return nil, err
	}
	if c.includeDiffStat {
		for index := range changes {
			stat, err := c.diffStat(ctx, repoPath, changes[index].CommitHash)
			if err != nil {
				return nil, err
			}
			changes[index].DiffStat = stat
		}
	}
	return changes, nil
}

func (c *GitClient) diffStat(ctx context.Context, repoPath string, commitHash string) (string, error) {
	output, err := exec.CommandContext(ctx, c.binary, "-C", repoPath, "show", "--stat", "--oneline", "--no-renames", "--format=", commitHash).Output()
	if err != nil {
		return "", fmt.Errorf("git show diffstat: %w", err)
	}
	return validation.CleanString(string(output)), nil
}

func parseLogOutput(output string) ([]common.Change, error) {
	output = strings.TrimSpace(output)
	if output == "" {
		return []common.Change{}, nil
	}

	changes := []common.Change{}
	var current *common.Change
	for _, rawLine := range strings.Split(output, "\n") {
		line := validation.CleanString(rawLine)
		if line == "" {
			if current != nil {
				changes = append(changes, *current)
				current = nil
			}
			continue
		}
		parts := strings.Split(line, "\x1f")
		if len(parts) == 4 {
			if current != nil {
				changes = append(changes, *current)
			}
			changedAt, err := time.Parse(time.RFC3339, parts[2])
			if err != nil {
				return nil, fmt.Errorf("parse git commit time: %w", err)
			}
			current = &common.Change{
				CommitHash: parts[0],
				Author:     parts[1],
				ChangedAt:  changedAt,
				Subject:    parts[3],
				Files:      []string{},
			}
			continue
		}
		if current != nil {
			current.Files = append(current.Files, line)
		}
	}
	if current != nil {
		changes = append(changes, *current)
	}
	return changes, nil
}
