package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/scout-app/api/internal/db"
	"github.com/scout-app/api/internal/handler"
	"github.com/scout-app/api/internal/live"
	"github.com/scout-app/api/internal/middleware"
	"github.com/scout-app/api/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := loadConfig()

	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("database connected")

	jwtExpiry, err := time.ParseDuration(cfg.JWTExpiry)
	if err != nil {
		jwtExpiry = 24 * time.Hour
	}

	userStore         := store.NewUserStore(pool)
	matchStore        := store.NewMatchStore(pool)
	standingsStore    := store.NewStandingsStore(pool)
	teamStore         := store.NewTeamStore(pool)
	competitionStore  := store.NewCompetitionStore(pool)

	hub := live.NewHub()
	go live.Poll(context.Background(), pool, hub, 5*time.Second)

	authHandler         := handler.NewAuthHandler(userStore, cfg.JWTSecret, jwtExpiry)
	matchHandler        := handler.NewMatchHandler(matchStore)
	standingsHandler    := handler.NewStandingsHandler(standingsStore)
	teamHandler         := handler.NewTeamHandler(teamStore)
	competitionsHandler := handler.NewCompetitionsHandler(competitionStore)
	wsHandler           := handler.NewWSHandler(hub)

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(cfg.CORSOrigins))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","version":"0.1.0"}`)
	})

	r.Mount("/v1/auth",         authHandler.Routes(cfg.JWTSecret))
	r.Mount("/v1/matches",      matchHandler.Routes())
	r.Mount("/v1/standings",    standingsHandler.Routes())
	r.Mount("/v1/teams",        teamHandler.Routes())
	r.Mount("/v1/competitions", competitionsHandler.Routes())
	r.Mount("/v1/live",         wsHandler.Routes())

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("server starting", "port", cfg.Port, "environment", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("shutting down gracefully")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}

type config struct {
	Port        string
	Environment string
	DatabaseURL string
	RedisURL    string
	RabbitMQURL string
	JWTSecret   string
	JWTExpiry   string
	CORSOrigins []string
}

func loadConfig() config {
	origins := getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:3001")
	return config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://scout:scout@localhost:5432/scout_dev?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://scout:scout@localhost:5672/"),
		JWTSecret:   getEnv("JWT_SECRET", "dev-secret-troque-em-producao-min-32-chars"),
		JWTExpiry:   getEnv("JWT_EXPIRY", "24h"),
		CORSOrigins: strings.Split(origins, ","),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
