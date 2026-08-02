/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// validateConfig validates the loaded configuration.
func validateConfig(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if err := validate.Struct(cfg); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	if err := validateEnvironment(cfg.App.Environment); err != nil {
		return err
	}

	return nil
}

func validateEnvironment(env string) error {
	switch env {
	case "dev", "stage", "pre-prod", "prod":
		return nil
	default:
		return fmt.Errorf("invalid environment: %s. Must be one of: dev, stage, pre-prod, prod", env)
	}
}
