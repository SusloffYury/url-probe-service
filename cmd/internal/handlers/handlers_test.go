package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"url-probe-service/cmd/internal/auth"
	"url-probe-service/cmd/internal/config"
	"url-probe-service/cmd/internal/models"
	"url-probe-service/cmd/internal/workerpool"

	"log/slog"
)

func setupTestHandler(t *testing.T) *HTTPHandler {
	cfg := &config.Config{
		MaxURLsPerReq: 5,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool := workerpool.New(1, logger)
	pool.Start()
	t.Cleanup(func() { pool.Stop() })
	authManager := auth.New(30 * time.Second)
	return New(authManager, pool, cfg, logger)
}

func TestHandleLogin_Success(t *testing.T) {
	h := setupTestHandler(t)

	body, _ := json.Marshal(map[string]string{
		"login":    "admin",
		"password": "password123",
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleLogin(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}

	if resp["token"] == "" {
		t.Fatal("expected token, got empty string")
	}
}

func TestHandleLogin_Fail(t *testing.T) {
	h := setupTestHandler(t)

	body, _ := json.Marshal(map[string]string{
		"login":    "admin",
		"password": "wrongpass",
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.HandleLogin(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestHandleURLBatchCheck_Unauthorized(t *testing.T) {
	h := setupTestHandler(t)

	reqBody := `{"urls":["https://example.com"]}`
	req := httptest.NewRequest(http.MethodPost, "/check-urls", bytes.NewReader([]byte(reqBody)))
	w := httptest.NewRecorder()

	h.RequireAuth(h.HandleURLBatchCheck)(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestHandleURLBatchCheck_Success(t *testing.T) {
	h := setupTestHandler(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/200" {
			w.WriteHeader(200)
		} else {
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	token := h.authService.Generate()

	urls := []string{ts.URL + "/200", ts.URL + "/404"}
	payload, _ := json.Marshal(map[string][]string{"urls": urls})
	req := httptest.NewRequest(http.MethodPost, "/check-urls", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	h.RequireAuth(h.HandleURLBatchCheck)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp []models.Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}

	if len(resp) != len(urls) {
		t.Fatalf("expected %d results, got %d", len(urls), len(resp))
	}

	for i, r := range resp {
		if r.URL != urls[i] {
			t.Errorf("expected url %s, got %s", urls[i], r.URL)
		}
		if r.Status != 200 && r.Status != 404 {
			t.Errorf("unexpected status %d", r.Status)
		}
	}
}

func TestHandleURLBatchCheck_TooManyURLs(t *testing.T) {
	h := setupTestHandler(t)
	token := h.authService.Generate()

	urls := []string{"u1", "u2", "u3", "u4", "u5", "u6"}
	payload, _ := json.Marshal(map[string][]string{"urls": urls})
	req := httptest.NewRequest(http.MethodPost, "/check-urls", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	h.RequireAuth(h.HandleURLBatchCheck)(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleURLBatchCheck_EmptyList(t *testing.T) {
	h := setupTestHandler(t)
	token := h.authService.Generate()

	payload, _ := json.Marshal(map[string][]string{"urls": []string{}})
	req := httptest.NewRequest(http.MethodPost, "/check-urls", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	h.RequireAuth(h.HandleURLBatchCheck)(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
