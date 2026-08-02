/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package requestcontext

type Key string

const (
	RequestID Key = "request_id"
	UserID    Key = "user_id"
	TraceID   Key = "trace_id"
)
