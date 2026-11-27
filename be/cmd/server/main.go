package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/keyboard-shop/be/internal/cache"
	"github.com/keyboard-shop/be/internal/config"
	"github.com/keyboard-shop/be/internal/httpapi"
	"github.com/keyboard-shop/be/internal/metrics"
	"github.com/keyboard-shop/be/internal/repository"
	"github.com/keyboard-shop/be/internal/service"
)

// Gắn lúc build: -ldflags "-X main.version=1.2.3 -X main.commit=abc123"
var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	// `server healthcheck` dùng cho HEALTHCHECK của Docker (image distroless không có curl).
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(version, commit)
	if err != nil {
		return err
	}
	log := newLogger(cfg.LogLevel)
	slog.SetDefault(log)

	db, err := repository.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr:         net.JoinHostPort(cfg.RedisHost, cfg.RedisPort),
		DialTimeout:  500 * time.Millisecond,
		ReadTimeout:  200 * time.Millisecond,
		WriteTimeout: 200 * time.Millisecond,
		MaxRetries:   1,
	})
	defer rdb.Close()
	rc := cache.NewRedis(rdb, cfg.CacheTTL, log)

	products := service.NewProductService(repository.NewProductRepo(db), rc)
	orders := service.NewOrderService(repository.NewOrderRepo(db), products)

	metrics.AppInfo.WithLabelValues(cfg.AppVersion, cfg.GitCommit).Set(1)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpapi.NewRouter(httpapi.Deps{
			Log: log, Products: products, Orders: orders, DB: dbPinger{db}, Cache: rc,
			Version: cfg.AppVersion, Commit: cfg.GitCommit, FailRate: cfg.FailRate, Slow: cfg.SlowDelay,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("server starting", "port", cfg.Port, "version", cfg.AppVersion,
			"fail_rate", cfg.FailRate, "slow_ms", cfg.SlowDelay.Milliseconds())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// Tắt êm: ngừng nhận request mới, chờ request đang chạy xong (tối đa ShutdownWait).
	log.Info("shutting down", "timeout", cfg.ShutdownWait.String())
	shCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownWait)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("server stopped")
	return nil
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

type dbPinger struct{ db *sql.DB }

func (p dbPinger) Ping(ctx context.Context) error { return p.db.PingContext(ctx) }
