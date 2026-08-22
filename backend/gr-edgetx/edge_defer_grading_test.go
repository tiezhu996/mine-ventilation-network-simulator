package edgetx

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

	"mine-ventilation-network-simulator/backend/internal/config"
	"mine-ventilation-network-simulator/backend/internal/router"
)

func edgeDeferEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:edge_defer_grading_"+edgeTestName(t)+"?mode=memory&cache=shared")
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

func edgeTestName(t *testing.T) string {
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

func edgeBody() map[string]interface{} {
	return map[string]interface{}{
		"code": "AW-GRADING-1", "from_node_id": 1, "to_node_id": 3,
		"resistance_ns2m8": 1.5, "area_m2": 6.0, "max_velocity_ms": 8,
		"door_state": "open", "enabled": true, "critical_path": false, "version": 1,
	}
}

func TestEdgeUpdateVersionConflictStatus(t *testing.T) {
	engine := edgeDeferEngine(t)
	loginBody := []byte(`{"email":"engineer@mine.local","password":"Ventilate!2026"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	engine.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login failed: %d", loginRec.Code)
	}
	var loginPayload struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginPayload)
	token := loginPayload.Data.Token

	createBody, _ := json.Marshal(edgeBody())
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/edges", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", "Bearer "+token)
	createRec := httptest.NewRecorder()
	engine.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create edge failed: %d %s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		Data struct {
			ID uint `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	updateBody := edgeBody()
	updateBody["version"] = 999
	raw, _ := json.Marshal(updateBody)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/edges/"+strconv.FormatUint(uint64(created.Data.ID), 10), bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("version conflict update should be 409, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEdgeDupCodeStatus(t *testing.T) {
	engine := edgeDeferEngine(t)
	loginBody := []byte(`{"email":"engineer@mine.local","password":"Ventilate!2026"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	engine.ServeHTTP(loginRec, loginReq)
	var loginPayload struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginPayload)
	token := loginPayload.Data.Token

	createBody, _ := json.Marshal(edgeBody())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/edges", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create edge failed: %d", rec.Code)
	}

	dupBody, _ := json.Marshal(edgeBody())
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/edges", bytes.NewReader(dupBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Fatalf("duplicate edge code should be 409, got %d: %s", rec2.Code, rec2.Body.String())
	}
}
