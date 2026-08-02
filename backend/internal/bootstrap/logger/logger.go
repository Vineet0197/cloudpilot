/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package logger

import "go.uber.org/zap"

type ComponentName string

const (
	ComponentAPI          ComponentName = "api"
	ComponentPlanner      ComponentName = "planner"
	ComponentInvestigator ComponentName = "investigator"
	ComponentDiagnosis    ComponentName = "diagnosis"
	ComponentRemediation  ComponentName = "remediation"
	ComponentReviewer     ComponentName = "reviewer"

	ComponentKubernetes ComponentName = "kubernetes"
	ComponentAWS        ComponentName = "aws"
	ComponentAI         ComponentName = "ai"
	ComponentOpenAI     ComponentName = "openai"

	ComponentHTTP     ComponentName = "http"
	ComponentWorkflow ComponentName = "workflow"
	ComponentDatabase ComponentName = "database"
)

type Logger interface {
	Debug(msg string, fields ...zap.Field)
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Fatal(msg string, fields ...zap.Field)

	Named(component ComponentName) Logger
	With(fields ...zap.Field) Logger
	Sync() error
}

type zapLogger struct {
	logger *zap.Logger
}

func (l *zapLogger) Debug(msg string, fields ...zap.Field) {
	l.logger.Debug(msg, fields...)
}

func (l *zapLogger) Info(msg string, fields ...zap.Field) {
	l.logger.Info(msg, fields...)
}

func (l *zapLogger) Warn(msg string, fields ...zap.Field) {
	l.logger.Warn(msg, fields...)
}

func (l *zapLogger) Error(msg string, fields ...zap.Field) {
	l.logger.Error(msg, fields...)
}

func (l *zapLogger) Fatal(msg string, fields ...zap.Field) {
	l.logger.Fatal(msg, fields...)
}

func (l *zapLogger) Named(component ComponentName) Logger {
	return &zapLogger{
		logger: l.logger.Named(string(component)),
	}
}

func (l *zapLogger) With(fields ...zap.Field) Logger {
	return &zapLogger{
		logger: l.logger.With(fields...),
	}
}

func (l *zapLogger) Sync() error {
	return l.logger.Sync()
}
