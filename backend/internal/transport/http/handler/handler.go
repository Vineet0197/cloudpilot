/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package handler

import "github.com/gin-gonic/gin"

type Registrar interface {
	Register(router gin.IRoutes)
}
