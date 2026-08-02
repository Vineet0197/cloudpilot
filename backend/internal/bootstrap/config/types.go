/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package config

import (
	"net"
	"strconv"
)

// FeaturesConfig contains feature flags configuration
type FeaturesConfig struct {
	AIEnabled         bool `mapstructure:"aiEnabled"`
	AutoRemediation   bool `mapstructure:"autoRemediation"`
	GithubIntegration bool `mapstructure:"githubIntegration"`
	AWSIntegration    bool `mapstructure:"awsIntegration"`
	KubernetesEnabled bool `mapstructure:"kubernetesEnabled"`
}

// Config represents the application configuration
type Config struct {
	App           AppConfig           `mapstructure:"app"`
	Features      FeaturesConfig      `mapstructure:"features"`
	Adapters      AdaptersConfig      `mapstructure:"adapters"`
	Persistence   PersistenceConfig   `mapstructure:"persistence"`
	HTTP          HTTPConfig          `mapstructure:"http"`
	Log           LogConfig           `mapstructure:"log"`
	Registry      RegistryConfig      `mapstructure:"registry"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Kubernetes    KubernetesConfig    `mapstructure:"kubernetes"`
	Observability ObservabilityConfig `mapstructure:"observability"`
	GitOps        GitOpsConfig        `mapstructure:"gitops"`
	AWS           AWSConfig           `mapstructure:"aws"`
	AI            AIConfig            `mapstructure:"ai"`
	OpenAI        OpenAIConfig        `mapstructure:"openai"`
	Ollama        OllamaConfig        `mapstructure:"ollama"`
}

type AdaptersConfig struct {
	Demo          AdapterToggleConfig `mapstructure:"demo"`
	Kubernetes    AdapterToggleConfig `mapstructure:"kubernetes"`
	Observability AdapterToggleConfig `mapstructure:"observability"`
	GitOps        AdapterToggleConfig `mapstructure:"gitops"`
}

type AdapterToggleConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type PersistenceConfig struct {
	Provider string `mapstructure:"provider" validate:"required,oneof=memory postgres"`
}

// AppConfig contains application metadata
type AppConfig struct {
	Name        string `mapstructure:"name" validate:"required"`
	Environment string `mapstructure:"environment" validate:"required"`
	Version     string `mapstructure:"version" validate:"required"`
}

// HTTPConfig contains HTTP server configuration
type HTTPConfig struct {
	Host string     `mapstructure:"host" validate:"required"`
	Port int        `mapstructure:"port" validate:"required,min=1,max=65535"`
	CORS CORSConfig `mapstructure:"cors"`
	Auth AuthConfig `mapstructure:"auth"`
}

type CORSConfig struct {
	Enabled          bool     `mapstructure:"enabled"`
	AllowedOrigins   []string `mapstructure:"allowedOrigins"`
	AllowedMethods   []string `mapstructure:"allowedMethods"`
	AllowedHeaders   []string `mapstructure:"allowedHeaders"`
	ExposedHeaders   []string `mapstructure:"exposedHeaders"`
	AllowCredentials bool     `mapstructure:"allowCredentials"`
	MaxAgeSeconds    int      `mapstructure:"maxAgeSeconds"`
}

type AuthConfig struct {
	Enabled         bool     `mapstructure:"enabled"`
	APIKeys         []string `mapstructure:"apiKeys"`
	HeaderName      string   `mapstructure:"headerName"`
	PrincipalHeader string   `mapstructure:"principalHeader"`
}

// LogConfig contains logging configuration
type LogConfig struct {
	Level  string `mapstructure:"level" validate:"required"`
	Format string `mapstructure:"format" validate:"required"`
}

type RegistryConfig struct {
	ServicesPath string `mapstructure:"servicesPath" validate:"required"`
	PacksPath    string `mapstructure:"packsPath" validate:"required"`
	PoliciesPath string `mapstructure:"policiesPath" validate:"required"`
}

// DatabaseConfig contains Postgres configuration
type DatabaseConfig struct {
	URL          string `mapstructure:"url"`
	Host         string `mapstructure:"host" validate:"required"`
	Port         int    `mapstructure:"port" validate:"required,min=1,max=65535"`
	User         string `mapstructure:"user" validate:"required"`
	Password     string `mapstructure:"password"`
	Name         string `mapstructure:"name" validate:"required"`
	SSLMode      string `mapstructure:"sslmode" validate:"required"`
	MaxOpenConns int    `mapstructure:"maxOpenConns"`
	MaxIdleConns int    `mapstructure:"maxIdleConns"`
}

// KubernetesConfig contains Kubernetes connectivity configuration
type KubernetesConfig struct {
	KubectlBinary  string `mapstructure:"kubectlBinary"`
	KubeConfigPath string `mapstructure:"kubeConfigPath"`
	Context        string `mapstructure:"context"`
	Namespace      string `mapstructure:"namespace" validate:"required"`
}

type ObservabilityConfig struct {
	Metrics MetricsConfig `mapstructure:"metrics"`
	Logs    LogsConfig    `mapstructure:"logs"`
}

type MetricsConfig struct {
	BaseURL string `mapstructure:"baseURL"`
}

type LogsConfig struct {
	BaseURL string `mapstructure:"baseURL"`
	Limit   int    `mapstructure:"limit"`
}

type GitOpsConfig struct {
	RepoPath        string   `mapstructure:"repoPath"`
	Lookback        string   `mapstructure:"lookback"`
	PathHints       []string `mapstructure:"pathHints"`
	MaxCommits      int      `mapstructure:"maxCommits"`
	GitBinary       string   `mapstructure:"gitBinary"`
	IncludeDiffStat bool     `mapstructure:"includeDiffStat"`
}

// AWSConfig contains AWS SDK configuration
type AWSConfig struct {
	Region  string `mapstructure:"region" validate:"required"`
	Profile string `mapstructure:"profile"`
}

type AIConfig struct {
	Provider string `mapstructure:"provider" validate:"required,oneof=ollama openai"`
}

// OpenAIConfig contains LLM configuration
type OpenAIConfig struct {
	APIKey          string `mapstructure:"apiKey"`
	BaseURL         string `mapstructure:"baseURL" validate:"required,url"`
	Model           string `mapstructure:"model" validate:"required"`
	TimeoutSeconds  int    `mapstructure:"timeoutSeconds"`
	MaxOutputTokens int    `mapstructure:"maxOutputTokens"`
}

type OllamaConfig struct {
	BaseURL         string `mapstructure:"baseURL" validate:"required,url"`
	Model           string `mapstructure:"model" validate:"required"`
	TimeoutSeconds  int    `mapstructure:"timeoutSeconds"`
	MaxOutputTokens int    `mapstructure:"maxOutputTokens"`
}

func (c HTTPConfig) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}
