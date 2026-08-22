package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mine-ventilation-network-simulator/backend/internal/config"
	"mine-ventilation-network-simulator/backend/internal/router"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server_stopped", "error", err)
		os.Exit(1)
	}
}

// shutdownContext 构造停机上下文，在 timeout 到期后自动取消，避免活跃连接长期挂住停机。
func shutdownContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// shutdownServer 执行优雅停机，等待存量请求结束后返回。若超过 timeout 仍有未结束的请求，
// 视为尽力而为的降级：记录告警后强制结束，避免活跃连接长期挂住停机使进程无法退出。
func shutdownServer(server *http.Server, timeout time.Duration, logger *slog.Logger) error {
	ctx, cancel := shutdownContext(timeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn("shutdown_timeout_exceeded", "timeout", timeout.String(), "hint", "active requests forcibly closed")
			return nil
		}
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}

// startServer 启动监听并返回服务错误通道。
func startServer(server *http.Server, logger *slog.Logger) <-chan error {
	serverErrors := make(chan error)
	go func() {
		logger.Info("server_started")
		serverErrors <- server.ListenAndServe()
	}()
	return serverErrors
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	logger := config.ConfigureLogger(cfg.LogLevel)
	db, err := config.OpenDatabase(cfg)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	engine := router.New(cfg, db, logger)
	server := &http.Server{
		Addr: ":" + cfg.Port, Handler: engine,
	}

	serverErrors := startServer(server, logger)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case signal := <-signals:
		logger.Info("shutdown_requested", "signal", signal.String())
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	}

	if err := shutdownServer(server, cfg.ShutdownTimeout, logger); err != nil {
		return err
	}
	return nil
}
