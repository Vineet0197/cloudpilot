/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package handler

import (
	"github.com/Vineet0197/cloudpilot/internal/shared/errors/apperror"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

func HandleError(c *gin.Context, err error) {
	httpresponse.AppError(c, apperror.FromError(err))
}

func HandleBadRequest(c *gin.Context, message string) {
	httpresponse.AppError(c, apperror.BadRequest(message))
}
