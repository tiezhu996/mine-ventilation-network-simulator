package nodeerror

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

func nodeErrorEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:node_error_grading?mode=memory&cache=shared")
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

func nodeDoJSON(engine *gin.Engine, method, path, token string, body interface{}) (int, map[string]interface{}) {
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

func nodeLoginToken(engine *gin.Engine, t *testing.T) string {
	code, payload := nodeDoJSON(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": "engineer@mine.local", "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	return payload["data"].(map[string]interface{})["token"].(string)
}

func TestQueryMissingNodeStatus(t *testing.T) {
	engine := nodeErrorEngine(t)
	token := nodeLoginToken(engine, t)
	code, payload := nodeDoJSON(engine, http.MethodGet, "/api/v1/nodes/999999", token, nil)
	if code != http.StatusNotFound {
		t.Fatalf("missing node should be 404, got %d: %v", code, payload)
	}
}

func TestCreateDuplicateNodeStatus(t *testing.T) {
	engine := nodeErrorEngine(t)
	token := nodeLoginToken(engine, t)
	code, payload := nodeDoJSON(engine, http.MethodPost, "/api/v1/nodes", token, map[string]interface{}{
		"code": "INT-01", "node_type": "intake", "elevation_m": 10,
		"required_airflow_m3s": 0, "pressure_pa": 0, "status": "active",
	})
	if code != http.StatusConflict {
		t.Fatalf("duplicate node code should be 409, got %d: %v", code, payload)
	}
}
