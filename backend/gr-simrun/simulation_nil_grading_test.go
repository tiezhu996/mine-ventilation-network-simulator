package simrun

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

func simNilEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:simulation_nil_grading?mode=memory&cache=shared")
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

func simNilDo(engine *gin.Engine, method, path, token string, body interface{}) (int, map[string]interface{}) {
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

func simNilLogin(engine *gin.Engine, t *testing.T, email string) string {
	code, payload := simNilDo(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": email, "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	return payload["data"].(map[string]interface{})["token"].(string)
}

func TestGetMissingRunReturnsNotFound(t *testing.T) {
	engine := simNilEngine(t)
	token := simNilLogin(engine, t, "engineer@mine.local")
	code, payload := simNilDo(engine, http.MethodGet, "/api/v1/simulations/999999", token, nil)
	if code != http.StatusNotFound {
		t.Fatalf("missing simulation should be 404, got %d: %v", code, payload)
	}
	if payload["data"] != nil {
		t.Fatalf("missing simulation must not return data: %v", payload)
	}
}

func TestConfirmRisksMissingRunNoPanic(t *testing.T) {
	engine := simNilEngine(t)
	token := simNilLogin(engine, t, "reviewer@mine.local")
	code, payload := simNilDo(engine, http.MethodPost, "/api/v1/simulations/999999/confirm-risks", token, map[string]string{
		"note": "confirm note",
	})
	if code != http.StatusNotFound {
		t.Fatalf("confirm risks on missing run should be 404, got %d: %v", code, payload)
	}
}

func TestStartMissingScenarioNoPanic(t *testing.T) {
	engine := simNilEngine(t)
	token := simNilLogin(engine, t, "engineer@mine.local")
	code, payload := simNilDo(engine, http.MethodPost, "/api/v1/simulations", token, map[string]interface{}{
		"scenario_id": 999999,
	})
	if code != http.StatusNotFound {
		t.Fatalf("start simulation with missing scenario should be 404, got %d: %v", code, payload)
	}
}
