/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package common

import "time"

type Change struct {
	CommitHash string
	Author     string
	Subject    string
	ChangedAt  time.Time
	Files      []string
	DiffStat   string
}

type Query struct {
	RepoPath   string
	Since      time.Duration
	MaxCommits int
	PathHints  []string
}
