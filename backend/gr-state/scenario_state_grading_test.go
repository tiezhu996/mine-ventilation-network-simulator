package state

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

func stateEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:scenario_state_grading_"+stateName(t)+"?mode=memory&cache=shared")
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

func stateName(t *testing.T) string {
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

func stateDo(engine *gin.Engine, method, path, token string, body map[string]interface{}) (int, map[string]interface{}) {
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

func stateLogin(engine *gin.Engine, t *testing.T, email string) string {
	code, payload := stateDo(engine, http.MethodPost, "/api/v1/auth/login", "", map[string]interface{}{
		"email": email, "password": "Ventilate!2026",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, payload)
	}
	return payload["data"].(map[string]interface{})["token"].(string)
}

func stateCreateDraft(engine *gin.Engine, t *testing.T, token string) uint {
	code, payload := stateDo(engine, http.MethodPost, "/api/v1/scenarios", token, map[string]interface{}{
		"name": "Grading Draft", "description": "grading scenario for state machine",
		"fan_curve": []map[string]interface{}{
			{"flow_m3s": 0, "pressure_pa": 900},
			{"flow_m3s": 30, "pressure_pa": 600},
		},
		"operating_mode": "normal", "solver_tolerance": 0.02, "max_iterations": 80,
	})
	if code != http.StatusCreated {
		t.Fatalf("create scenario failed: %d %v", code, payload)
	}
	return uint(payload["data"].(map[string]interface{})["id"].(float64))
}

func stateTransition(engine *gin.Engine, t *testing.T, token string, id uint, target string, version uint) (int, map[string]interface{}) {
	code, payload := stateDo(engine, http.MethodPost, "/api/v1/scenarios/"+itoa7(int(id))+"/transition", token, map[string]interface{}{
		"target_status": target, "reason": "grading transition", "version": version,
	})
	return code, payload
}

func TestApprovedScenarioReopenBlocked(t *testing.T) {
	engine := stateEngine(t)
	admin := stateLogin(engine, t, "admin@mine.local")
	// find approved seed scenario
	_, payload := stateDo(engine, http.MethodGet, "/api/v1/scenarios?status=approved", admin, nil)
	list := payload["data"].([]interface{})
	if len(list) == 0 {
		t.Fatal("no approved scenario")
	}
	id := uint(list[0].(map[string]interface{})["id"].(float64))
	version := uint(list[0].(map[string]interface{})["version"].(float64))

	code, _ := stateTransition(engine, t, admin, id, "pending_review", version)
	if code != http.StatusConflict {
		t.Fatalf("approved scenario must not reopen for review, got %d", code)
	}
}

func TestPendingReviewArchiveBlocked(t *testing.T) {
	engine := stateEngine(t)
	engineer := stateLogin(engine, t, "engineer@mine.local")
	id := stateCreateDraft(engine, t, engineer)
	if code, _ := stateTransition(engine, t, engineer, id, "pending_review", 1); code != http.StatusOK {
		t.Fatalf("submit to review failed: %d", code)
	}
	reviewer := stateLogin(engine, t, "reviewer@mine.local")
	code, _ := stateTransition(engine, t, reviewer, id, "archived", 2)
	if code != http.StatusConflict {
		t.Fatalf("pending review must not be archived directly, got %d", code)
	}
}

func TestArchivedReactivateBlocked(t *testing.T) {
	engine := stateEngine(t)
	admin := stateLogin(engine, t, "admin@mine.local")
	_, payload := stateDo(engine, http.MethodGet, "/api/v1/scenarios?status=approved", admin, nil)
	list := payload["data"].([]interface{})
	if len(list) == 0 {
		t.Fatal("no approved scenario")
	}
	id := uint(list[0].(map[string]interface{})["id"].(float64))
	version := uint(list[0].(map[string]interface{})["version"].(float64))
	if code, _ := stateTransition(engine, t, admin, id, "archived", version); code != http.StatusOK {
		t.Fatalf("archive failed: %d", code)
	}
	code, _ := stateTransition(engine, t, admin, id, "draft", version+1)
	if code != http.StatusConflict {
		t.Fatalf("archived scenario must not be reactivated, got %d", code)
	}
}

func TestAdminCanSubmitScenario(t *testing.T) {
	engine := stateEngine(t)
	admin := stateLogin(engine, t, "admin@mine.local")
	id := stateCreateDraft(engine, t, admin)
	code, _ := stateTransition(engine, t, admin, id, "pending_review", 1)
	if code != http.StatusOK {
		t.Fatalf("admin should be able to submit a scenario, got %d", code)
	}
}

func TestPhantomStatusFilterRejected(t *testing.T) {
	engine := stateEngine(t)
	admin := stateLogin(engine, t, "admin@mine.local")
	code, _ := stateDo(engine, http.MethodGet, "/api/v1/scenarios?status=closed", admin, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("phantom status filter should be 400, got %d", code)
	}
}

func itoa7(v int) string {
	return strconv.Itoa(v)
}

func TestAdminCanCreateScenario(t *testing.T) {
	engine := stateEngine(t)
	admin := stateLogin(engine, t, "admin@mine.local")
	code, _ := stateDo(engine, http.MethodPost, "/api/v1/scenarios", admin, map[string]interface{}{
		"name": "Admin Draft", "description": "created by admin",
		"fan_curve": []map[string]interface{}{
			{"flow_m3s": 0, "pressure_pa": 900},
			{"flow_m3s": 30, "pressure_pa": 600},
		},
		"operating_mode": "normal", "solver_tolerance": 0.02, "max_iterations": 80,
	})
	if code != http.StatusCreated {
		t.Fatalf("admin should be able to create a scenario, got %d", code)
	}
}
