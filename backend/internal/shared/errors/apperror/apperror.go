/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package apperror

import (
	"errors"
	"net/http"

	authapp "github.com/Vineet0197/cloudpilot/internal/application/auth"
	incidentapp "github.com/Vineet0197/cloudpilot/internal/application/incident"
	investigationapp "github.com/Vineet0197/cloudpilot/internal/application/investigation"
	remediationapp "github.com/Vineet0197/cloudpilot/internal/application/remediation"
	reportapp "github.com/Vineet0197/cloudpilot/internal/application/report"
	serviceapp "github.com/Vineet0197/cloudpilot/internal/application/service"
	workflowapp "github.com/Vineet0197/cloudpilot/internal/application/workflow"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
)

const (
	CodeBadRequest       = "BAD_REQUEST"
	CodeNotFound         = "NOT_FOUND"
	CodeConflict         = "CONFLICT"
	CodeForbidden        = "FORBIDDEN"
	CodeApprovalRequired = "APPROVAL_REQUIRED"
	CodeUnauthorized     = "UNAUTHORIZED"
	CodeInternal         = "INTERNAL_SERVER_ERROR"
)

type Error struct {
	Status  int
	Code    string
	Message string
}

func New(status int, code string, message string) Error {
	return Error{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func BadRequest(message string) Error {
	return New(http.StatusBadRequest, CodeBadRequest, message)
}

func FromError(err error) Error {
	if err == nil {
		return New(http.StatusOK, "", "")
	}

	switch {
	case errors.Is(err, sharederrors.ErrNotFound), errors.Is(err, remediationdomain.ErrActionNotFound):
		return New(http.StatusNotFound, CodeNotFound, err.Error())
	case errors.Is(err, remediationapp.ErrPolicyDenied):
		return New(http.StatusForbidden, CodeForbidden, err.Error())
	case errors.Is(err, serviceapp.ErrForbidden):
		return New(http.StatusForbidden, CodeForbidden, err.Error())
	case errors.Is(err, authapp.ErrInvalidCredentials):
		return New(http.StatusUnauthorized, CodeUnauthorized, err.Error())
	case errors.Is(err, remediationapp.ErrApprovalRequired):
		return New(http.StatusConflict, CodeApprovalRequired, err.Error())
	case isInvalid(err):
		return New(http.StatusBadRequest, CodeBadRequest, err.Error())
	case isConflict(err):
		return New(http.StatusConflict, CodeConflict, err.Error())
	default:
		return New(http.StatusInternalServerError, CodeInternal, "An unexpected error occurred.")
	}
}

func isInvalid(err error) bool {
	return errors.Is(err, incidentapp.ErrInvalidCommand) ||
		errors.Is(err, authapp.ErrInvalidCommand) ||
		errors.Is(err, investigationapp.ErrInvalidCommand) ||
		errors.Is(err, remediationapp.ErrInvalidCommand) ||
		errors.Is(err, reportapp.ErrInvalidQuery) ||
		errors.Is(err, serviceapp.ErrInvalidCommand) ||
		errors.Is(err, workflowapp.ErrInvalidCommand) ||
		errors.Is(err, incidentdomain.ErrInvalidIncident) ||
		errors.Is(err, investigationdomain.ErrInvalidInvestigation) ||
		errors.Is(err, packdomain.ErrInvalidPack) ||
		errors.Is(err, policydomain.ErrInvalidPolicy) ||
		errors.Is(err, remediationdomain.ErrInvalidRemediation) ||
		errors.Is(err, servicedomain.ErrInvalidProfile) ||
		errors.Is(err, userdomain.ErrInvalidUser)
}

func isConflict(err error) bool {
	if errors.Is(err, authapp.ErrUserAlreadyExists) {
		return true
	}
	if serviceapp.IsConflict(err) {
		return true
	}
	if errors.Is(err, workflowapp.ErrRunAlreadyActive) {
		return true
	}
	return errors.Is(err, incidentdomain.ErrInvalidTransition) ||
		errors.Is(err, investigationdomain.ErrInvalidTransition) ||
		errors.Is(err, investigationdomain.ErrDuplicateEvidence) ||
		errors.Is(err, investigationdomain.ErrDuplicateHypothesis) ||
		errors.Is(err, remediationdomain.ErrInvalidActionTransition) ||
		errors.Is(err, remediationdomain.ErrDuplicateAction)
}
