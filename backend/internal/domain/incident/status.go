/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import "fmt"

type Status string

const (
	StatusOpen             Status = "open"
	StatusInvestigating    Status = "investigating"
	StatusAwaitingApproval Status = "awaiting_approval"
	StatusResolved         Status = "resolved"
	StatusClosed           Status = "closed"
)

func (s Status) String() string {
	return string(s)
}

func (s Status) IsValid() bool {
	switch s {
	case StatusOpen, StatusInvestigating, StatusAwaitingApproval, StatusResolved, StatusClosed:
		return true
	default:
		return false
	}
}

func (s Status) CanTransitionTo(next Status) bool {
	if !s.IsValid() || !next.IsValid() {
		return false
	}
	if s == next {
		return true
	}
	switch s {
	case StatusOpen:
		return next == StatusInvestigating || next == StatusClosed
	case StatusInvestigating:
		return next == StatusAwaitingApproval || next == StatusResolved || next == StatusClosed
	case StatusAwaitingApproval:
		return next == StatusInvestigating || next == StatusResolved || next == StatusClosed
	case StatusResolved:
		return next == StatusOpen || next == StatusClosed
	case StatusClosed:
		return false
	default:
		return false
	}
}

type Severity string

const (
	SeveritySEV1 Severity = "SEV1"
	SeveritySEV2 Severity = "SEV2"
	SeveritySEV3 Severity = "SEV3"
	SeveritySEV4 Severity = "SEV4"
)

func (s Severity) String() string {
	return string(s)
}

func (s Severity) IsValid() bool {
	switch s {
	case SeveritySEV1, SeveritySEV2, SeveritySEV3, SeveritySEV4:
		return true
	default:
		return false
	}
}

func (s Severity) Priority() int {
	switch s {
	case SeveritySEV1:
		return 1
	case SeveritySEV2:
		return 2
	case SeveritySEV3:
		return 3
	case SeveritySEV4:
		return 4
	default:
		return 0
	}
}

func ParseStatus(value string) (Status, error) {
	status := Status(value)
	if !status.IsValid() {
		return "", fmt.Errorf("%w: status %q", ErrInvalidIncident, value)
	}
	return status, nil
}

func ParseSeverity(value string) (Severity, error) {
	severity := Severity(value)
	if !severity.IsValid() {
		return "", fmt.Errorf("%w: severity %q", ErrInvalidIncident, value)
	}
	return severity, nil
}
