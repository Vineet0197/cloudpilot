/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

type CreateServiceRequest struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Environment string            `json:"environment"`
	Namespace   string            `json:"namespace"`
	Selectors   map[string]string `json:"selectors"`
	PackIDs     []string          `json:"pack_ids"`
	Signals     map[string]string `json:"signals"`
	Metadata    map[string]string `json:"metadata"`
}

func (r CreateServiceRequest) ToCommand(principal *inbound.Principal) inbound.RegisterServiceCommand {
	return inbound.RegisterServiceCommand{
		Principal:   principal,
		ID:          servicedomain.ID(r.ID),
		Name:        r.Name,
		Environment: servicedomain.Environment(r.Environment),
		Namespace:   r.Namespace,
		Selectors:   r.Selectors,
		PackIDs:     r.PackIDs,
		Signals:     r.Signals,
		Metadata:    r.Metadata,
	}
}

type ServiceResponse struct {
	ID          servicedomain.ID          `json:"id"`
	Name        string                    `json:"name"`
	Environment servicedomain.Environment `json:"environment"`
	Namespace   string                    `json:"namespace"`
	Selectors   map[string]string         `json:"selectors"`
	PackIDs     []string                  `json:"pack_ids"`
	Signals     map[string]string         `json:"signals,omitempty"`
	Metadata    map[string]string         `json:"metadata,omitempty"`
}

func NewServiceResponse(profile *servicedomain.Profile) ServiceResponse {
	return ServiceResponse{
		ID:          profile.ID(),
		Name:        profile.Name(),
		Environment: profile.Environment(),
		Namespace:   profile.Namespace(),
		Selectors:   profile.Selectors(),
		PackIDs:     profile.PackIDs(),
		Signals:     profile.Signals(),
		Metadata:    profile.Metadata(),
	}
}

func NewServiceResponses(profiles []*servicedomain.Profile) []ServiceResponse {
	result := make([]ServiceResponse, 0, len(profiles))
	for _, profile := range profiles {
		result = append(result, NewServiceResponse(profile))
	}
	return result
}
