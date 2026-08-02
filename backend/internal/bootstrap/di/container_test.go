package di

import (
	"path/filepath"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
)

func TestNewContainerBuildsCompositionRoot(t *testing.T) {
	cfg := testConfig()
	log, err := logger.New(cfg.Log)
	if err != nil {
		t.Fatalf("logger New returned error: %v", err)
	}

	container, err := NewContainer(cfg, log)
	if err != nil {
		t.Fatalf("NewContainer returned error: %v", err)
	}

	if container.IncidentUseCase == nil {
		t.Fatalf("IncidentUseCase was not wired")
	}
	if container.InvestigationUseCase == nil {
		t.Fatalf("InvestigationUseCase was not wired")
	}
	if container.RemediationUseCase == nil {
		t.Fatalf("RemediationUseCase was not wired")
	}
	if container.ReportUseCase == nil {
		t.Fatalf("ReportUseCase was not wired")
	}
	if container.Server == nil {
		t.Fatalf("Server was not wired")
	}
}

func testConfig() *config.Config {
	return &config.Config{
		App: config.AppConfig{
			Name:        "cloudpilot",
			Environment: "dev",
			Version:     "test",
		},
		Features: config.FeaturesConfig{
			AIEnabled: false,
		},
		Adapters: config.AdaptersConfig{
			Demo: config.AdapterToggleConfig{Enabled: true},
		},
		HTTP: config.HTTPConfig{
			Host: "127.0.0.1",
			Port: 18080,
		},
		Log: config.LogConfig{
			Level:  "info",
			Format: "json",
		},
		Registry: config.RegistryConfig{
			ServicesPath: filepath.Join("..", "..", "..", "configs", "services"),
			PacksPath:    filepath.Join("..", "..", "..", "configs", "packs"),
			PoliciesPath: filepath.Join("..", "..", "..", "configs", "policies"),
		},
	}
}
