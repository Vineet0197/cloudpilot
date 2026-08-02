/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package response

import (
	"github.com/Vineet0197/cloudpilot/internal/shared/errors/apperror"
	"github.com/gin-gonic/gin"
)

func AppError(c *gin.Context, appErr apperror.Error) {
	c.JSON(appErr.Status, Response{
		Success: false,
		Error: &Error{
			Code:    appErr.Code,
			Message: appErr.Message,
		},
	})
}
