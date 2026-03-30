// Package handlers contains HTTP handlers for the auth URL probe service.
// It provides the main HTTPHandler that processes login requests and
// integrates with the authentication and worker pool services.
package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"url-probe-service/cmd/internal/auth"
	"url-probe-service/cmd/internal/config"
	"url-probe-service/cmd/internal/models"
	"url-probe-service/cmd/internal/workerpool"
)

type HTTPHandler struct {
	authService *auth.Manager
	taskPool    *workerpool.Pool
	cfg         *config.Config
	credentials map[string]string
	logger      *slog.Logger
}

func New(authSvc *auth.Manager, pool *workerpool.Pool, cfg *config.Config, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{
		authService: authSvc,
		taskPool:    pool,
		cfg:         cfg,
		logger:      logger,
		credentials: map[string]string{
			"admin": "password123",
		},
	}
}

func (h *HTTPHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("login attempt")
	if r.Method != http.MethodPost {
		h.logger.Warn("invalid method", "method", r.Method)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		Username string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.logger.Error("failed to decode login request", "error", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	expectedPassword, exists := h.credentials[input.Username]
	if !exists || expectedPassword != input.Password {
		h.logger.Warn("invalid credentials", "user", input.Username)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	token := h.authService.Generate()
	h.logger.Info("login success", "user", input.Username)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	}); err != nil {
		h.logger.Error("failed to encode login response", "error", err)
	}
}

func (h *HTTPHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		if !strings.HasPrefix(header, "Bearer ") {
			h.logger.Warn("missing bearer token")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		accessToken := strings.TrimPrefix(header, "Bearer ")

		if !h.authService.Validate(accessToken) {
			h.logger.Warn("invalid token")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.logger.Info("authorized request")
		next(w, r)
	}
}

func (h *HTTPHandler) HandleURLBatchCheck(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if r.Method != http.MethodPost {
		h.logger.Warn("invalid method",
			"method", r.Method,
			"path", r.URL.Path,
		)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Targets []string `json:"urls"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("failed to decode request body",
			"error", err,
		)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if len(payload.Targets) == 0 {
		h.logger.Warn("empty url list")
		http.Error(w, "urls list is empty", http.StatusBadRequest)
		return
	}

	if len(payload.Targets) > h.cfg.MaxURLsPerReq {
		h.logger.Warn("too many urls",
			"count", len(payload.Targets),
			"limit", h.cfg.MaxURLsPerReq,
		)
		http.Error(w, "too many urls", http.StatusBadRequest)
		return
	}

	h.logger.Info("starting url checks",
		"count", len(payload.Targets),
	)

	ctx := r.Context()

	resultStreams := make([]<-chan models.Result, len(payload.Targets))

	for i, url := range payload.Targets {
		h.logger.Debug("submit url to worker", "url", url)

		resultStreams[i] = h.taskPool.Submit(ctx, url)
	}

	finalResults := make([]models.Response, len(payload.Targets))

	for i, stream := range resultStreams {
		select {
		case res := <-stream:
			finalResults[i] = models.Response{
				URL:    res.URL,
				Status: res.Status,
				TimeMS: int(res.Time.Milliseconds()),
			}

			h.logger.Debug("url processed",
				"url", res.URL,
				"status", res.Status,
				"time_ms", res.Time.Milliseconds(),
			)

		case <-ctx.Done():
			h.logger.Warn("request cancelled",
				"error", ctx.Err(),
			)
			http.Error(w, "request cancelled", http.StatusRequestTimeout)
			return
		}
	}

	h.logger.Info("completed url checks",
		"count", len(finalResults),
		"duration_ms", time.Since(start).Milliseconds(),
	)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(finalResults); err != nil {
		h.logger.Error("failed to encode response",
			"error", err,
		)
	}
}
