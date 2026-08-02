/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"fmt"
	"strings"
	"time"
)

type EvidenceID string
type Source string
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Evidence struct {
	id          EvidenceID
	source      Source
	query       string
	rawRef      string
	summary     string
	severity    Severity
	confidence  Confidence
	collectedAt time.Time
}

type NewEvidenceParams struct {
	ID          EvidenceID
	Source      Source
	Query       string
	RawRef      string
	Summary     string
	Severity    Severity
	Confidence  Confidence
	CollectedAt time.Time
}

func NewEvidence(params NewEvidenceParams) (Evidence, error) {
	collectedAt := params.CollectedAt
	if collectedAt.IsZero() {
		collectedAt = time.Now().UTC()
	}
	evidence := Evidence{
		id:          params.ID,
		source:      Source(strings.TrimSpace(string(params.Source))),
		query:       strings.TrimSpace(params.Query),
		rawRef:      strings.TrimSpace(params.RawRef),
		summary:     strings.TrimSpace(params.Summary),
		severity:    params.Severity,
		confidence:  params.Confidence,
		collectedAt: collectedAt,
	}
	if err := evidence.Validate(); err != nil {
		return Evidence{}, err
	}
	return evidence, nil
}

func (e Evidence) Validate() error {
	if strings.TrimSpace(string(e.id)) == "" {
		return fmt.Errorf("%w: evidence id is required", ErrInvalidInvestigation)
	}
	if strings.TrimSpace(string(e.source)) == "" {
		return fmt.Errorf("%w: evidence source is required", ErrInvalidInvestigation)
	}
	if e.summary == "" {
		return fmt.Errorf("%w: evidence summary is required", ErrInvalidInvestigation)
	}
	if !e.severity.IsValid() {
		return fmt.Errorf("%w: evidence severity %q", ErrInvalidInvestigation, e.severity)
	}
	if !e.confidence.IsValid() {
		return fmt.Errorf("%w: evidence confidence must be between 0 and 1", ErrInvalidInvestigation)
	}
	if e.collectedAt.IsZero() {
		return fmt.Errorf("%w: evidence collected time is required", ErrInvalidInvestigation)
	}
	return nil
}

func (s Severity) IsValid() bool {
	switch s {
	case SeverityInfo, SeverityWarning, SeverityCritical:
		return true
	default:
		return false
	}
}

func (e Evidence) ID() EvidenceID {
	return e.id
}

func (e Evidence) Source() Source {
	return e.source
}

func (e Evidence) Query() string {
	return e.query
}

func (e Evidence) RawRef() string {
	return e.rawRef
}

func (e Evidence) Summary() string {
	return e.summary
}

func (e Evidence) Severity() Severity {
	return e.severity
}

func (e Evidence) Confidence() Confidence {
	return e.confidence
}

func (e Evidence) CollectedAt() time.Time {
	return e.collectedAt
}
