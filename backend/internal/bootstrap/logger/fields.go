/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package logger

import (
	"time"

	"go.uber.org/zap"
)

type FieldKey string

const (
	FieldKeyRequestID  FieldKey = "request_id"
	FieldKeyIncidentID FieldKey = "incident_id"
	FieldKeyCluster    FieldKey = "cluster"
	FieldKeyNamespace  FieldKey = "namespace"
	FieldKeyAgent      FieldKey = "agent"
	FieldKeyTool       FieldKey = "tool"
)

func RequestID(id string) zap.Field {
	return zap.String(string(FieldKeyRequestID), id)
}

func IncidentID(id string) zap.Field {
	return zap.String(string(FieldKeyIncidentID), id)
}

func Cluster(name string) zap.Field {
	return zap.String(string(FieldKeyCluster), name)
}

func Namespace(ns string) zap.Field {
	return zap.String(string(FieldKeyNamespace), ns)
}

func Agent(name string) zap.Field {
	return zap.String(string(FieldKeyAgent), name)
}

func Tool(name string) zap.Field {
	return zap.String(string(FieldKeyTool), name)
}

func Error(err error) zap.Field {
	return zap.Error(err)
}

func Method(method string) zap.Field {
	return zap.String("method", method)
}

func Path(path string) zap.Field {
	return zap.String("path", path)
}

func Status(code int) zap.Field {
	return zap.Int("status", code)
}

func Latency(d time.Duration) zap.Field {
	return zap.Duration("latency", d)
}

func ClientIP(ip string) zap.Field {
	return zap.String("client_ip", ip)
}
