package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/rafael-takahashi/slate/backend/internal/config"
	"github.com/rafael-takahashi/slate/backend/internal/db"
	"github.com/rafael-takahashi/slate/backend/internal/handlers"
	"github.com/rafael-takahashi/slate/backend/internal/pow"
	"github.com/rafael-takahashi/slate/backend/internal/ratelimit"
	"github.com/rafael-takahashi/slate/backend/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db.connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		logger.Error("db.migrate", "err", err)
		os.Exit(1)
	}

	slateRepo := storage.NewSlateRepo(pool)
	reportRepo := storage.NewReportRepo(pool)
	powSvc := pow.New(cfg.PoWDifficulty)

	writeRL := ratelimit.New(ratelimit.Spec{PerMinute: 30, Burst: 10})
	readRL := ratelimit.New(ratelimit.Spec{PerMinute: 300, Burst: 50})
	reportRL := ratelimit.New(ratelimit.Spec{PerMinute: 5, Burst: 5})

	slateH := &handlers.SlateHandler{Slates: slateRepo, PoW: powSvc, WriteRL: writeRL, ReadRL: readRL}
	reportH := &handlers.ReportHandler{Reports: reportRepo, RL: reportRL}
	powH := &handlers.PoWHandler{PoW: powSvc}

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	}))
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestLogger(&slogFormatter{logger: logger}))
	r.Use(middleware.Recoverer)

	r.Get("/healthz", handlers.Health)
	r.Get("/robots.txt", handlers.Robots)
	r.Route("/slate", func(r chi.Router) {
		r.Get("/*", slateH.Get)
		r.Post("/*", slateH.Post)
	})
	r.Get("/pow/challenge", powH.Challenge)
	r.Post("/report", reportH.Post)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen", "err", err)
			cancel()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "err", err)
	}
}

type slogFormatter struct{ logger *slog.Logger }

func (f *slogFormatter) NewLogEntry(r *http.Request) middleware.LogEntry {
	return &slogEntry{logger: f.logger, r: r}
}

type slogEntry struct {
	logger *slog.Logger
	r      *http.Request
}

func (e *slogEntry) Write(status, bytes int, _ http.Header, elapsed time.Duration, _ any) {
	e.logger.Info("http",
		"method", e.r.Method,
		"path", e.r.URL.Path,
		"status", status,
		"bytes", bytes,
		"ip", handlers.ClientIP(e.r),
		"dur_ms", elapsed.Milliseconds(),
	)
}

func (e *slogEntry) Panic(v any, stack []byte) {
	e.logger.Error("panic",
		"err", v,
		"path", e.r.URL.Path,
		"stack", string(stack),
	)
}
