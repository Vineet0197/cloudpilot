/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	"context"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/adapters/persistence/memory"
	"github.com/Vineet0197/cloudpilot/internal/adapters/persistence/postgres"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/registry"
	"go.uber.org/zap"
)

func (c *Container) buildInfrastructure() error {
	if err := c.buildPersistence(); err != nil {
		return err
	}

	services, err := registry.LoadServiceCatalog(c.Config.Registry.ServicesPath)
	if err != nil {
		return err
	}
	packs, err := registry.LoadPackRegistry(c.Config.Registry.PacksPath)
	if err != nil {
		return err
	}
	policies, err := registry.LoadPolicyRepository(c.Config.Registry.PoliciesPath)
	if err != nil {
		return err
	}
	c.Services = services
	c.Packs = packs
	c.Policies = policies
	return nil
}

func (c *Container) buildPersistence() error {
	provider := strings.ToLower(strings.TrimSpace(c.Config.Persistence.Provider))
	if provider == "" {
		provider = "memory"
	}
	switch provider {
	case "memory":
		c.buildMemoryPersistence()
		c.Logger.Named(logger.ComponentDatabase).Info("memory persistence enabled")
		return nil
	case "postgres":
		return c.buildPostgresPersistence()
	default:
		return fmt.Errorf("unsupported persistence provider %q", c.Config.Persistence.Provider)
	}
}

func (c *Container) buildMemoryPersistence() {
	store := memory.NewStore()
	c.Incidents = store.Incidents()
	c.Investigations = store.Investigations()
	c.Remediations = store.Remediations()
	c.WorkflowRuns = store.WorkflowRuns()
	c.ProgressEvents = store.ProgressEvents()
	c.Users = store.Users()
}

func (c *Container) buildPostgresPersistence() error {
	store, err := postgres.NewStore(context.Background(), postgres.Options{
		URL:          c.Config.Database.URL,
		Host:         c.Config.Database.Host,
		Port:         c.Config.Database.Port,
		User:         c.Config.Database.User,
		Password:     c.Config.Database.Password,
		Name:         c.Config.Database.Name,
		SSLMode:      c.Config.Database.SSLMode,
		MaxOpenConns: c.Config.Database.MaxOpenConns,
		MaxIdleConns: c.Config.Database.MaxIdleConns,
	})
	if err != nil {
		return err
	}
	c.Incidents = store.Incidents()
	c.Investigations = store.Investigations()
	c.Remediations = store.Remediations()
	c.WorkflowRuns = store.WorkflowRuns()
	c.ProgressEvents = store.ProgressEvents()
	c.Users = store.Users()
	c.closers = append(c.closers, store.Close)
	c.Logger.Named(logger.ComponentDatabase).Info("postgres persistence enabled",
		zap.String("host", c.Config.Database.Host),
		zap.String("database", c.Config.Database.Name),
		zap.Bool("database_url", strings.TrimSpace(c.Config.Database.URL) != ""),
	)
	return nil
}
