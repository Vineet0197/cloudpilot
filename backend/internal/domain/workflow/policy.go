/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package workflow

import (
	"errors"
	"time"
)

var ErrInvalidWorkflow = errors.New("invalid workflow")

type StepPolicy struct {
	Timeout     time.Duration
	MaxAttempts int
	RetryDelay  time.Duration
}

func (p StepPolicy) Normalized() StepPolicy {
	if p.Timeout <= 0 {
		p.Timeout = 20 * time.Second
	}
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = 1
	}
	if p.RetryDelay < 0 {
		p.RetryDelay = 0
	}
	return p
}

type Policy struct {
	CollectEvidence    StepPolicy
	RankHypotheses     StepPolicy
	ProposeRemediation StepPolicy
	BuildReport        StepPolicy
}

func DefaultPolicy() Policy {
	return Policy{
		CollectEvidence:    StepPolicy{Timeout: 45 * time.Second, MaxAttempts: 2, RetryDelay: 500 * time.Millisecond},
		RankHypotheses:     StepPolicy{Timeout: 20 * time.Second, MaxAttempts: 2, RetryDelay: 300 * time.Millisecond},
		ProposeRemediation: StepPolicy{Timeout: 20 * time.Second, MaxAttempts: 2, RetryDelay: 300 * time.Millisecond},
		BuildReport:        StepPolicy{Timeout: 10 * time.Second, MaxAttempts: 1},
	}
}
