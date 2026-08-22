package authctx

import (
	"context"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"mine-ventilation-network-simulator/backend/internal/model"
	"mine-ventilation-network-simulator/backend/internal/repository"
	"mine-ventilation-network-simulator/backend/internal/service"
)

func gr005SupportCtxDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:support_ctx_grading_"+gr005CtxTestName(t)+"?mode=memory&cache=shared"), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.AuditEvent{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func gr005CtxTestName(t *testing.T) string {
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

func gr005SupportCtxSvc(db *gorm.DB) *service.SupportService {
	return service.NewSupportService(repository.NewSupportRepository(db), "grading-secret-at-least-32-bytes-long!!", 8*time.Hour)
}

func gr005CancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func gr005SeedCtxUser(t *testing.T, db *gorm.DB) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("Ventilate!2026"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if err := db.Create(&model.User{Email: "ctx@mine.local", DisplayName: "ctx", PasswordHash: string(hash), Role: "engineer", Active: true}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
}

func TestAuthenticateTokenHonorsCancellation(t *testing.T) {
	db := gr005SupportCtxDB(t)
	gr005SeedCtxUser(t, db)
	svc := gr005SupportCtxSvc(db)
	result, err := svc.Login(context.Background(), "ctx@mine.local", "Ventilate!2026")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, err := svc.AuthenticateToken(gr005CancelledContext(), result.Token); err == nil {
		t.Fatal("authenticate must fail when the request context is cancelled")
	}
}

func TestListAuditsHonorsCancellation(t *testing.T) {
	db := gr005SupportCtxDB(t)
	if err := db.Create(&model.AuditEvent{RequestID: "req", ActorID: 1, ActorEmail: "a@b.local", Action: "x", EntityType: "system", EntityID: 1, BeforeState: "{}", AfterState: "{}", Metadata: "{}"}).Error; err != nil {
		t.Fatalf("seed audit: %v", err)
	}
	svc := gr005SupportCtxSvc(db)
	_, _, _, _, err := svc.ListAudits(gr005CancelledContext(), service.AuditQuery{Page: 1, PageSize: 25})
	if err == nil {
		t.Fatal("list audits must fail when the request context is cancelled")
	}
}

func TestLoginHonorsCancellation(t *testing.T) {
	db := gr005SupportCtxDB(t)
	gr005SeedCtxUser(t, db)
	svc := gr005SupportCtxSvc(db)
	_, err := svc.Login(gr005CancelledContext(), "ctx@mine.local", "Ventilate!2026")
	if err == nil {
		t.Fatal("login must fail when the request context is cancelled")
	}
}

func TestReadyHonorsCancellation(t *testing.T) {
	db := gr005SupportCtxDB(t)
	svc := gr005SupportCtxSvc(db)
	if err := svc.Ready(gr005CancelledContext()); err == nil {
		t.Fatal("ready check must fail when the request context is cancelled")
	}
}