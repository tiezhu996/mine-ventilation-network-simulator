package authctx

import (
	"context"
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

func gr005AuthCtxEngine(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_DSN", "file:auth_ctx_grading?mode=memory&cache=shared")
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

func TestAuthMiddlewareHonorsCancellation(t *testing.T) {
	engine := gr005AuthCtxEngine(t)
	loginBody := `{"email":"engineer@mine.local","password":"Ventilate!2026"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", io.NopCloser(newStrReader(loginBody)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d", rec.Code)
	}
	var payload struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode login: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil).WithContext(ctx)
	meReq.Header.Set("Authorization", "Bearer "+payload.Data.Token)
	meRec := httptest.NewRecorder()
	engine.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("cancelled request should be rejected with 401, got %d", meRec.Code)
	}
}

type strReader struct{ s string }

func newStrReader(s string) *strReader { return &strReader{s: s} }

func (r *strReader) Read(p []byte) (int, error) {
	if len(r.s) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.s)
	r.s = r.s[n:]
	return n, nil
}

var _ = gin.Mode
