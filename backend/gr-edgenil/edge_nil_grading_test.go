package edgenil

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"mine-ventilation-network-simulator/backend/internal/router"

	"mine-ventilation-network-simulator/backend/internal/config"
)

func edgeNilEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:edge_nil_grading_"+edgeNilName(t)+"?mode=memory&cache=shared")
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

func edgeNilName(t *testing.T) string {
	name := t.Name()
	out := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		}
	}
	return string(out)
}

func edgeNilDo(engine *gin.Engine, method, path, token string, body map[string]interface{}) (int, map[string]interface{}) {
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

func edgeNilLogin(engine *gin.Engine, t *testing.T, email string) string {
	code, payload := edgeNilDo(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]interface{}{
		"email": email, "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	return payload["data"].(map[string]interface{})["token"].(string)
}

func edgeNilBody(enabled interface{}) map[string]interface{} {
	return map[string]interface{}{
		"code": "AW-NIL-1", "from_node_id": 1, "to_node_id": 3,
		"resistance_ns2m8": 1.5, "area_m2": 6.0, "max_velocity_ms": 8,
		"door_state": "open", "enabled": enabled, "critical_path": false, "version": 1,
	}
}

func TestCreateEdgeMissingEnabledBadRequest(t *testing.T) {
	engine := edgeNilEngine(t)
	token := edgeNilLogin(engine, t, "engineer@mine.local")
	body := edgeNilBody(nil)
	delete(body, "enabled")
	code, payload := edgeNilDo(engine, http.MethodPost, "/api/v1/edges", token, body)
	if code != http.StatusBadRequest {
		t.Fatalf("missing enabled on create should be 400, got %d: %v", code, payload)
	}
}

func TestUpdateEdgeMissingEnabledBadRequest(t *testing.T) {
	engine := edgeNilEngine(t)
	token := edgeNilLogin(engine, t, "engineer@mine.local")
	code, payload := edgeNilDo(engine, http.MethodPost, "/api/v1/edges", token, edgeNilBody(true))
	if code != http.StatusCreated {
		t.Fatalf("create edge failed: %d %v", code, payload)
	}
	id := uint(payload["data"].(map[string]interface{})["id"].(float64))

	body := edgeNilBody(nil)
	delete(body, "enabled")
	code, payload = edgeNilDo(engine, http.MethodPut, "/api/v1/edges/"+itoa9(int(id)), token, body)
	if code != http.StatusBadRequest {
		t.Fatalf("missing enabled on update should be 400, got %d: %v", code, payload)
	}
}

func TestCreateEdgeRequiresEngineerRole(t *testing.T) {
	engine := edgeNilEngine(t)
	token := edgeNilLogin(engine, t, "reviewer@mine.local")
	code, payload := edgeNilDo(engine, http.MethodPost, "/api/v1/edges", token, edgeNilBody(true))
	if code != http.StatusForbidden {
		t.Fatalf("reviewer creating edge should be 403, got %d: %v", code, payload)
	}
}

func TestUpdateEdgeRequiresEngineerRole(t *testing.T) {
	engine := edgeNilEngine(t)
	token := edgeNilLogin(engine, t, "reviewer@mine.local")
	code, payload := edgeNilDo(engine, http.MethodPut, "/api/v1/edges/1", token, edgeNilBody(true))
	if code != http.StatusForbidden {
		t.Fatalf("reviewer updating edge should be 403, got %d: %v", code, payload)
	}
}

func itoa9(v int) string {
	return strconv.Itoa(v)
}
