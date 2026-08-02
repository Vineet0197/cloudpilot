/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package local

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/gitops/common"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

type Reader struct {
	client     Client
	repoPath   string
	lookback   time.Duration
	maxCommits int
	pathHints  []string
}

type ReaderOptions struct {
	Client     Client
	RepoPath   string
	Lookback   time.Duration
	MaxCommits int
	PathHints  []string
}

var _ outbound.ChangeReader = (*Reader)(nil)

func NewReader(options ReaderOptions) *Reader {
	return &Reader{
		client:     options.Client,
		repoPath:   validation.CleanString(options.RepoPath),
		lookback:   options.Lookback,
		maxCommits: options.MaxCommits,
		pathHints:  validation.UniqueStrings(options.PathHints),
	}
}

func (r *Reader) RecentChanges(ctx context.Context, profile *servicedomain.Profile) ([]investigation.Evidence, error) {
	if profile == nil {
		return nil, fmt.Errorf("gitops reader: service profile is required")
	}
	if r.client == nil {
		return nil, fmt.Errorf("gitops reader: client is required")
	}

	configuredPathHints := validation.UniqueStrings(r.pathHints)
	serviceHints := profileHints(profile)
	changes, err := r.client.RecentChanges(ctx, common.Query{
		RepoPath:   r.repoPath,
		Since:      r.lookback,
		MaxCommits: r.maxCommits,
		PathHints:  append(configuredPathHints, serviceHints...),
	})
	if err != nil {
		return nil, err
	}

	matched := filterChanges(changes, configuredPathHints, serviceHints)
	item, err := changeEvidence(profile, matched, append(configuredPathHints, serviceHints...))
	if err != nil {
		return nil, err
	}
	return []investigation.Evidence{item}, nil
}

func changeEvidence(profile *servicedomain.Profile, changes []common.Change, pathHints []string) (investigation.Evidence, error) {
	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.52)
	summary := "No recent GitOps changes matched this service profile."
	if len(changes) > 0 {
		severity = investigation.SeverityWarning
		confidence = 0.81
		summary = fmt.Sprintf("%d recent GitOps change(s) matched this service profile: %s", len(changes), changeSummary(changes))
	}
	return investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-gitops-changes-%s", profile.ID())),
		Source:     "GitOps",
		Query:      fmt.Sprintf("recent commits matching hints: %s", strings.Join(pathHints, ",")),
		RawRef:     fmt.Sprintf("gitops://service/%s/recent-changes", profile.ID()),
		Summary:    summary,
		Severity:   severity,
		Confidence: confidence,
	})
}

func filterChanges(changes []common.Change, pathHints []string, serviceHints []string) []common.Change {
	cleanPathHints := lowerStrings(pathHints)
	cleanServiceHints := lowerStrings(serviceHints)
	if len(cleanServiceHints) == 0 {
		return changes
	}

	result := []common.Change{}
	for _, change := range changes {
		if serviceMatches(change, cleanServiceHints) && pathScopeMatches(change, cleanPathHints) {
			result = append(result, change)
		}
	}
	return result
}

func serviceMatches(change common.Change, hints []string) bool {
	subject := strings.ToLower(change.Subject)
	for _, hint := range hints {
		if strings.Contains(subject, hint) {
			return true
		}
	}
	for _, file := range change.Files {
		file = strings.ToLower(file)
		for _, hint := range hints {
			if strings.Contains(file, hint) {
				return true
			}
		}
	}
	return false
}

func pathScopeMatches(change common.Change, hints []string) bool {
	if len(hints) == 0 {
		return true
	}
	for _, file := range change.Files {
		file = strings.ToLower(file)
		for _, hint := range hints {
			if strings.Contains(file, hint) {
				return true
			}
		}
	}
	return false
}

func profileHints(profile *servicedomain.Profile) []string {
	hints := []string{string(profile.ID()), profile.Name(), profile.Namespace()}
	for _, packID := range profile.PackIDs() {
		hints = append(hints, packID)
	}
	for key, value := range profile.Selectors() {
		hints = append(hints, key, value)
	}
	for key, value := range profile.Metadata() {
		hints = append(hints, key, value)
	}
	return validation.UniqueStrings(hints)
}

func lowerStrings(values []string) []string {
	result := []string{}
	for _, value := range validation.UniqueStrings(values) {
		value = strings.ToLower(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func changeSummary(changes []common.Change) string {
	parts := make([]string, 0, len(changes))
	for _, change := range changes {
		hash := change.CommitHash
		if len(hash) > 12 {
			hash = hash[:12]
		}
		fileCount := len(change.Files)
		parts = append(parts, fmt.Sprintf("%s %q by %s touching %d file(s)", hash, change.Subject, change.Author, fileCount))
	}
	return strings.Join(parts, "; ")
}
