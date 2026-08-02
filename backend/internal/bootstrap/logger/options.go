/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package logger

import (
	"fmt"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"go.uber.org/zap"
)

func New(cfg config.LogConfig) (Logger, error) {
	var zapCfg zap.Config

	switch cfg.Level {
	case "debug":
		zapCfg = zap.NewDevelopmentConfig()

	default:
		zapCfg = zap.NewProductionConfig()
	}

	logger, err := zapCfg.Build()
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	return &zapLogger{
		logger: logger,
	}, nil
}
