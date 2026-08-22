package main

import (
	"testing"
	"time"

	"mine-ventilation-network-simulator/backend/internal/config"
)

func TestShutdownContextExpires(t *testing.T) {
	ctx, cancel := shutdownContext(100 * time.Millisecond)
	defer cancel()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown context should expire after the configured timeout")
	}
}

func TestShutdownTimeoutDefault(t *testing.T) {
	t.Setenv("SHUTDOWN_TIMEOUT", "")
	t.Setenv("PORT", "0")
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("JWT_SECRET", "grading-secret-at-least-32-bytes-long!!")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.ShutdownTimeout < 5*time.Second {
		t.Fatalf("default shutdown timeout must be a sane non-zero duration, got %v", cfg.ShutdownTimeout)
	}
}

func TestJWTDefault(t *testing.T) {
	t.Setenv("JWT_TTL", "")
	t.Setenv("PORT", "0")
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("JWT_SECRET", "grading-secret-at-least-32-bytes-long!!")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.JWTTTL < time.Hour {
		t.Fatalf("default JWT TTL must be a sane non-zero duration, got %v", cfg.JWTTTL)
	}
}

func TestAutoMigrateDefault(t *testing.T) {
	t.Setenv("DB_AUTO_MIGRATE", "")
	t.Setenv("PORT", "0")
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("JWT_SECRET", "grading-secret-at-least-32-bytes-long!!")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !cfg.AutoMigrate {
		t.Fatal("fresh deployments must auto-migrate the database by default")
	}
}

func TestSeedDataDefault(t *testing.T) {
	t.Setenv("SEED_DATA", "")
	t.Setenv("PORT", "0")
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("JWT_SECRET", "grading-secret-at-least-32-bytes-long!!")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !cfg.SeedData {
		t.Fatal("fresh deployments must seed the database by default")
	}
}
