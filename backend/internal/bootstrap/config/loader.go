/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// loadConfig loads the configuration from config.yaml,
// .env and environment variables.
func loadConfig() (*Config, error) {
	// Load .env if present
	_ = godotenv.Load()

	v := viper.New()

	// Configuration file
	v.SetConfigName("app")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")

	// Environment variable support
	v.SetEnvPrefix("CLOUDPILOT")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Default values
	setDefaults(v)

	// Secrets should be loaded from environment variables
	v.BindEnv("openai.apiKey", "OPENAI_API_KEY")
	v.BindEnv("database.url", "DATABASE_URL")
	v.BindEnv("database.password", "DB_PASSWORD")
	v.BindEnv("http.port", "PORT")
	v.BindEnv("http.auth.apiKeys", "CLOUDPILOT_API_KEYS")
	v.BindEnv("http.cors.allowedOrigins", "CLOUDPILOT_HTTP_CORS_ALLOWED_ORIGINS")
	v.BindEnv("http.cors.allowedOrigins", "CLOUDPILOT_HTTP_CORS_ALLOWEDORIGINS")

	// Read config file (optional)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("unable to read config file: %w", err)
		}
	}

	cfg := &Config{}

	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unable to unmarshal config: %w", err)
	}
	applyEnvListOverrides(cfg)

	return cfg, nil
}

func applyEnvListOverrides(cfg *Config) {
	if value := strings.TrimSpace(firstNonEmptyEnv("CLOUDPILOT_HTTP_CORS_ALLOWED_ORIGINS", "CLOUDPILOT_HTTP_CORS_ALLOWEDORIGINS")); value != "" {
		cfg.HTTP.CORS.AllowedOrigins = splitCSV(value)
	}
	if value := strings.TrimSpace(firstNonEmptyEnv("CLOUDPILOT_API_KEYS")); value != "" {
		cfg.HTTP.Auth.APIKeys = splitCSV(value)
	}
}

func firstNonEmptyEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

var getenv = func(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "cloudpilot")
	v.SetDefault("app.environment", "dev")
	v.SetDefault("app.version", "0.1.0")

	v.SetDefault("features.aiEnabled", true)
	v.SetDefault("features.autoRemediation", false)
	v.SetDefault("features.githubIntegration", false)
	v.SetDefault("features.awsIntegration", false)
	v.SetDefault("features.kubernetesEnabled", false)

	v.SetDefault("adapters.demo.enabled", true)
	v.SetDefault("adapters.kubernetes.enabled", false)
	v.SetDefault("adapters.observability.enabled", false)
	v.SetDefault("adapters.gitops.enabled", false)

	v.SetDefault("persistence.provider", "memory")

	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.port", 80)
	v.SetDefault("http.cors.enabled", true)
	v.SetDefault("http.cors.allowedOrigins", []string{"http://localhost:3000", "http://127.0.0.1:3000"})
	v.SetDefault("http.cors.allowedMethods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"})
	v.SetDefault("http.cors.allowedHeaders", []string{"Authorization", "Content-Type", "X-Request-ID", "X-Actor"})
	v.SetDefault("http.cors.exposedHeaders", []string{"X-Request-ID"})
	v.SetDefault("http.cors.allowCredentials", false)
	v.SetDefault("http.cors.maxAgeSeconds", 600)
	v.SetDefault("http.auth.enabled", false)
	v.SetDefault("http.auth.apiKeys", []string{})
	v.SetDefault("http.auth.headerName", "Authorization")
	v.SetDefault("http.auth.principalHeader", "X-Actor")

	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")

	v.SetDefault("registry.servicesPath", "configs/services")
	v.SetDefault("registry.packsPath", "configs/packs")
	v.SetDefault("registry.policiesPath", "configs/policies")

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.name", "cloudpilot")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.maxOpenConns", 10)
	v.SetDefault("database.maxIdleConns", 5)

	v.SetDefault("kubernetes.namespace", "default")
	v.SetDefault("kubernetes.kubectlBinary", "kubectl")
	v.SetDefault("observability.metrics.baseURL", "")
	v.SetDefault("observability.logs.baseURL", "")
	v.SetDefault("observability.logs.limit", 100)

	v.SetDefault("gitops.repoPath", "")
	v.SetDefault("gitops.lookback", "24h")
	v.SetDefault("gitops.pathHints", []string{"k8s", "manifests", "helm", "charts", "deploy"})
	v.SetDefault("gitops.maxCommits", 20)
	v.SetDefault("gitops.gitBinary", "git")
	v.SetDefault("gitops.includeDiffStat", true)

	v.SetDefault("aws.region", "ap-south-1")

	v.SetDefault("ai.provider", "ollama")

	v.SetDefault("openai.baseURL", "https://api.openai.com/v1")
	v.SetDefault("openai.model", "gpt-5")
	v.SetDefault("openai.timeoutSeconds", 45)
	v.SetDefault("openai.maxOutputTokens", 2200)

	v.SetDefault("ollama.baseURL", "http://localhost:11434")
	v.SetDefault("ollama.model", "llama3.1:8b")
	v.SetDefault("ollama.timeoutSeconds", 90)
	v.SetDefault("ollama.maxOutputTokens", 2200)
}
