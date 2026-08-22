package ratelimit

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mine-ventilation-network-simulator/backend/internal/router"

	"mine-ventilation-network-simulator/backend/internal/config"
)

func rateLimitScopeEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:ratelimit_scope_grading?mode=memory&cache=shared")
	t.Setenv("JWT_SECRET", "grading-secret-at-least-32-bytes-long!!")
	t.Setenv("PORT", "0")
	t.Setenv("DB_AUTO_MIGRATE", "true")
	t.Setenv("SEED_DATA", "true")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	db, err := config.OpenDatabase(cfg)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return router.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func doJSON(engine *gin.Engine, method, path, token string, body interface{}) (int, map[string]interface{}) {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	var payload map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec.Code, payload
}

func TestRateLimitScopeIsolation(t *testing.T) {
	engine := rateLimitScopeEngine(t)

	code, payload := doJSON(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": "engineer@mine.local", "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	token := payload["data"].(map[string]interface{})["token"].(string)

	// 11 more attempts consume the login quota (12 total allowed).
	for i := 0; i < 11; i++ {
		code, _ = doJSON(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email": "engineer@mine.local", "password": "wrong-password",
		})
		if code != http.StatusUnauthorized {
			t.Fatalf("wrong login attempt %d unexpected %d", i, code)
		}
	}
	// 13th attempt must be limited by the login limiter.
	code, _ = doJSON(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": "engineer@mine.local", "password": "wrong-password",
	})
	if code != http.StatusTooManyRequests {
		t.Fatalf("login limiter should block 13th attempt, got %d", code)
	}

	// Simulation start must not inherit the login quota.
	_, listPayload := doJSON(engine, http.MethodGet, "/api/v1/scenarios?status=approved", token, nil)
	scenarios, ok := listPayload["data"].([]interface{})
	if !ok || len(scenarios) == 0 {
		t.Fatalf("no approved scenario seeded: %v", listPayload)
	}
	scenarioID := uint(scenarios[0].(map[string]interface{})["id"].(float64))
	code, _ = doJSON(engine, http.MethodPost, "/api/v1/simulations", token, map[string]interface{}{
		"scenario_id": scenarioID,
	})
	if code != http.StatusCreated {
		t.Fatalf("simulation start should not be limited by login quota, got %d", code)
	}
}
