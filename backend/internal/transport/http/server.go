/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
)

type Server struct {
	httpServer *http.Server

	config *config.Config
	logger logger.Logger
}

func NewServer(
	cfg *config.Config,
	log logger.Logger,
	handler http.Handler,
) *Server {

	server := &http.Server{
		Addr:         cfg.HTTP.Address(),
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return &Server{
		httpServer: server,
		config:     cfg,
		logger:     log.Named(logger.ComponentHTTP),
	}
}

func (s *Server) Run() error {
	s.logger.Info("starting HTTP server")

	err := s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down HTTP Server")
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) Address() string {
	return s.httpServer.Addr
}

func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}
