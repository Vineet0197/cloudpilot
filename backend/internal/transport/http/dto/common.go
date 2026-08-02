/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

type ActorRequest struct {
	Actor string `json:"actor"`
}

type StateChangeRequest struct {
	Actor  string `json:"actor"`
	Reason string `json:"reason"`
}
