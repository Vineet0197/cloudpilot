/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package common

import (
	"context"
	"errors"
)

var ErrModelResponse = errors.New("invalid AI model response")

type JSONRequest struct {
	Instructions string
	Input        string
	Name         string
	Description  string
	Schema       map[string]any
}

type JSONGenerator interface {
	GenerateJSON(ctx context.Context, request JSONRequest, target any) error
}
