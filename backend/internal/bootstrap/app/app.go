/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	di "github.com/Vineet0197/cloudpilot/internal/bootstrap/di"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	httpserver "github.com/Vineet0197/cloudpilot/internal/transport/http"
)

type App struct {
	config *config.Config
	logger logger.Logger

	server    *httpserver.Server
	container *di.Container
}

func New() (*App, error) {

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// Create logger
	log, err := logger.New(cfg.Log)
	if err != nil {
		return nil, err
	}

	// Build dependencies
	container, err := di.NewContainer(cfg, log)
	if err != nil {
		return nil, err
	}

	return &App{
		config:    cfg,
		logger:    log,
		server:    container.Server,
		container: container,
	}, nil
}

func (a *App) Run() error {
	errCh := make(chan error, 1)

	go func() {
		errCh <- a.server.Run()
	}()

	sigCh := make(chan os.Signal, 1)

	signal.Notify(
		sigCh,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	select {

	case err := <-errCh:
		return err

	case <-sigCh:
		return a.shutdown()
	}
}

func (a *App) shutdown() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	a.logger.Info("shutting down application")

	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}
	if err := a.container.Close(); err != nil {
		return err
	}

	a.logger.Info("application stopped")

	return nil
}
