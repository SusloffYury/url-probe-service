package main

import (
	"log"
	"net/http"
	"time"
	"url-probe-service/cmd/internal/config"
	"url-probe-service/cmd/internal/server"
)

func main() {
	cfg := config.Load()

	srv := server.New(cfg)

	httpServer := &http.Server{
		Addr:         cfg.Address,
		Handler:      srv.Router(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server started on %s", cfg.Address)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
