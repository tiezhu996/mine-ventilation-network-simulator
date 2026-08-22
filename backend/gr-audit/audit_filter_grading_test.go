package audit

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

func auditEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:audit_filter_grading_"+auditName(t)+"?mode=memory&cache=shared")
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

func auditName(t *testing.T) string {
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

func auditDo(engine *gin.Engine, method, path, token string, body map[string]interface{}) (int, map[string]interface{}) {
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

func auditLogin(engine *gin.Engine, t *testing.T, email string) string {
	code, payload := auditDo(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]interface{}{
		"email": email, "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	return payload["data"].(map[string]interface{})["token"].(string)
}

func auditList(engine *gin.Engine, t *testing.T, token, query string) []map[string]interface{} {
	code, payload := auditDo(engine, http.MethodGet, "/api/v1/audits"+query, token, nil)
	if code != http.StatusOK {
		t.Fatalf("audit list failed: %d %v", code, payload)
	}
	items, _ := payload["data"].([]interface{})
	out := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		out = append(out, it.(map[string]interface{}))
	}
	return out
}

func auditCreateScenario(engine *gin.Engine, t *testing.T, token string) {
	code, payload := auditDo(engine, http.MethodPost, "/api/v1/scenarios", token, map[string]interface{}{
		"name": "Audit Scenario", "description": "grading audit scenario",
		"fan_curve": []map[string]interface{}{
			{"flow_m3s": 0, "pressure_pa": 900},
			{"flow_m3s": 30, "pressure_pa": 600},
		},
		"operating_mode": "normal", "solver_tolerance": 0.02, "max_iterations": 80,
	})
	if code != http.StatusCreated {
		t.Fatalf("create scenario failed: %d %v", code, payload)
	}
}

func TestAuditStateFilterUsesAfterState(t *testing.T) {
	engine := auditEngine(t)
	token := auditLogin(engine, t, "engineer@mine.local")
	auditCreateScenario(engine, t, token)
	// submit to review to produce an audit whose before_state is draft and after_state is pending_review
	_, list := auditDo(engine, http.MethodGet, "/api/v1/scenarios?status=draft", token, nil)
	drafts := list["data"].([]interface{})
	if len(drafts) == 0 {
		t.Fatal("no draft scenario")
	}
	id := uint(drafts[0].(map[string]interface{})["id"].(float64))
	version := uint(drafts[0].(map[string]interface{})["version"].(float64))
	auditDo(engine, http.MethodPost, "/api/v1/scenarios/"+itoa8(int(id))+"/transition", token, map[string]interface{}{
		"target_status": "pending_review", "reason": "grading", "version": version,
	})
	admin := auditLogin(engine, t, "admin@mine.local")
	items := auditList(engine, t, admin, "?status=pending_review")
	if len(items) == 0 {
		t.Fatalf("audit status filter should find pending_review events, got 0")
	}
}

func TestAuditActionPrefixFilter(t *testing.T) {
	engine := auditEngine(t)
	token := auditLogin(engine, t, "engineer@mine.local")
	auditCreateScenario(engine, t, token)
	admin := auditLogin(engine, t, "admin@mine.local")
	items := auditList(engine, t, admin, "?action=fan_scenario")
	if len(items) == 0 {
		t.Fatalf("audit action prefix filter should find fan_scenario events, got 0")
	}
}

func TestAuditActorFilter(t *testing.T) {
	engine := auditEngine(t)
	token := auditLogin(engine, t, "engineer@mine.local")
	auditCreateScenario(engine, t, token)
	admin := auditLogin(engine, t, "admin@mine.local")
	items := auditList(engine, t, admin, "?actor=engineer")
	if len(items) == 0 {
		t.Fatalf("audit actor filter should find engineer events, got 0")
	}
}

func TestAuditEntityTypeFilter(t *testing.T) {
	engine := auditEngine(t)
	token := auditLogin(engine, t, "engineer@mine.local")
	code, payload := auditDo(engine, http.MethodPost, "/api/v1/nodes", token, map[string]interface{}{
		"code": "AUDIT-NODE-1", "node_type": "junction", "elevation_m": 0,
		"required_airflow_m3s": 0, "pressure_pa": 0, "status": "active",
	})
	if code != http.StatusCreated {
		t.Fatalf("create node failed: %d %v", code, payload)
	}
	admin := auditLogin(engine, t, "admin@mine.local")
	items := auditList(engine, t, admin, "?entity_type=ventilation_node")
	if len(items) == 0 {
		t.Fatalf("audit entity_type filter should find ventilation_node events, got 0")
	}
	for _, item := range items {
		if item["entity_type"] != "ventilation_node" {
			t.Fatalf("filter returned wrong entity_type: %v", item["entity_type"])
		}
	}
}

func TestAuditTimeRangeFilter(t *testing.T) {
	engine := auditEngine(t)
	token := auditLogin(engine, t, "engineer@mine.local")
	auditCreateScenario(engine, t, token)
	admin := auditLogin(engine, t, "admin@mine.local")
	items := auditList(engine, t, admin, "?from=2099-01-01T00%3A00%3A00Z")
	if len(items) != 0 {
		t.Fatalf("audit time range filter should exclude past events, got %d", len(items))
	}
}

func itoa8(v int) string {
	return strconv.Itoa(v)
}
