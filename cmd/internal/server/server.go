// Package server is responsible for initializing and running the HTTP server.
// It wires together the handlers, middleware, and configuration, and manages
// server lifecycle including graceful shutdown.
package server

import (
	"log/slog"
	"net/http"
	"url-probe-service/cmd/internal/auth"
	"url-probe-service/cmd/internal/config"
	"url-probe-service/cmd/internal/handlers"
	"url-probe-service/cmd/internal/workerpool"
)

type Server struct {
	handler *handlers.HTTPHandler
}

func New(cfg *config.Config) *Server {
	logger := slog.Default()

	pool := workerpool.New(cfg.Workers, logger)
	pool.Start()

	authService := auth.New(cfg.TokenTTL)

	h := handlers.New(authService, pool, cfg, logger)

	return &Server{
		handler: h,
	}
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", s.handler.HandleLogin)

	protectedCheck := s.handler.RequireAuth(s.handler.HandleURLBatchCheck)
	mux.HandleFunc("/check-urls", protectedCheck)

	return mux
}
