/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"fmt"
	"strings"
)

type HypothesisID string
type Confidence float64

type Hypothesis struct {
	id                       HypothesisID
	statement                string
	confidence               Confidence
	supportingEvidenceIDs    []EvidenceID
	contradictingEvidenceIDs []EvidenceID
}

type NewHypothesisParams struct {
	ID                       HypothesisID
	Statement                string
	Confidence               Confidence
	SupportingEvidenceIDs    []EvidenceID
	ContradictingEvidenceIDs []EvidenceID
}

func NewHypothesis(params NewHypothesisParams) (Hypothesis, error) {
	hypothesis := Hypothesis{
		id:                       params.ID,
		statement:                strings.TrimSpace(params.Statement),
		confidence:               params.Confidence,
		supportingEvidenceIDs:    append([]EvidenceID(nil), params.SupportingEvidenceIDs...),
		contradictingEvidenceIDs: append([]EvidenceID(nil), params.ContradictingEvidenceIDs...),
	}
	if err := hypothesis.Validate(); err != nil {
		return Hypothesis{}, err
	}
	return hypothesis, nil
}

func (h Hypothesis) Validate() error {
	if strings.TrimSpace(string(h.id)) == "" {
		return fmt.Errorf("%w: hypothesis id is required", ErrInvalidInvestigation)
	}
	if h.statement == "" {
		return fmt.Errorf("%w: hypothesis statement is required", ErrInvalidInvestigation)
	}
	if !h.confidence.IsValid() {
		return fmt.Errorf("%w: hypothesis confidence must be between 0 and 1", ErrInvalidInvestigation)
	}
	return nil
}

func (c Confidence) IsValid() bool {
	return c >= 0 && c <= 1
}

func (h Hypothesis) ID() HypothesisID {
	return h.id
}

func (h Hypothesis) Statement() string {
	return h.statement
}

func (h Hypothesis) Confidence() Confidence {
	return h.confidence
}

func (h Hypothesis) SupportingEvidenceIDs() []EvidenceID {
	return append([]EvidenceID(nil), h.supportingEvidenceIDs...)
}

func (h Hypothesis) ContradictingEvidenceIDs() []EvidenceID {
	return append([]EvidenceID(nil), h.contradictingEvidenceIDs...)
}
