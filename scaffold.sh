#!/usr/bin/env bash
# scaffold.sh — Gera a estrutura completa do projeto Scout
# Uso: bash scaffold.sh /Volumes/KINGSTON/Projects/sports_app
# Se nenhum argumento for passado, usa o diretório atual.

set -euo pipefail

# ─── Destino ──────────────────────────────────────────────────────────────────
ROOT="${1:-$(pwd)}"
echo "📁 Criando estrutura em: $ROOT"

# ─── Helpers ──────────────────────────────────────────────────────────────────
mkd() { mkdir -p "$ROOT/$1"; }
mkf() {                          # mkf <path> <conteúdo heredoc>
  local path="$ROOT/$1"
  mkdir -p "$(dirname "$path")"
  cat > "$path"
  echo "  ✓ $1"
}

# ─── Diretórios ───────────────────────────────────────────────────────────────
echo ""
echo "📂 Criando diretórios..."

mkd "apps/api/cmd/server"
mkd "apps/api/internal/handler"
mkd "apps/api/internal/middleware"
mkd "apps/api/internal/service"
mkd "apps/api/internal/repository"
mkd "apps/api/internal/domain"
mkd "apps/api/internal/ws"
mkd "apps/api/pkg/jwt"
mkd "apps/api/pkg/pagination"
mkd "apps/api/pkg/validator"
mkd "apps/api/test/api"
mkd "apps/api/test/integration"
mkd "apps/api/test/fixtures"

mkd "apps/workers/standings"
mkd "apps/workers/fantasy"
mkd "apps/workers/odds"

mkd "apps/scores/app/matches/[id]"
mkd "apps/scores/app/teams/[id]"
mkd "apps/scores/app/standings/[competitionId]"
mkd "apps/scores/components/match-card"
mkd "apps/scores/components/match-detail"
mkd "apps/scores/components/standings-table"
mkd "apps/scores/components/odds-widget"
mkd "apps/scores/components/celebration"
mkd "apps/scores/components/live-dot"
mkd "apps/scores/lib"
mkd "apps/scores/tests/components"
mkd "apps/scores/tests/e2e"

mkd "apps/fantasy/app/draft/[leagueId]"
mkd "apps/fantasy/app/league/[id]"
mkd "apps/fantasy/components/draft-room"
mkd "apps/fantasy/components/roster"
mkd "apps/fantasy/components/matchup"
mkd "apps/fantasy/components/standings"
mkd "apps/fantasy/lib"
mkd "apps/fantasy/tests/components"
mkd "apps/fantasy/tests/e2e"

mkd "packages/ui/components"
mkd "packages/ui/tokens"
mkd "packages/shared/types"
mkd "packages/shared/schemas"
mkd "packages/config"

mkd "db/migrations"
mkd "db/seeds"

mkd "docs/adr"
mkd "docs/skills"

mkd "nginx"
mkd ".github/workflows"

echo "  ✓ diretórios criados"

# ─── Arquivos raiz ────────────────────────────────────────────────────────────
echo ""
echo "📝 Criando arquivos raiz..."

mkf ".gitignore" << 'EOF'
# Dependencies
node_modules/
vendor/

# Build outputs
dist/
.next/
out/
*.exe
*.test

# Environment
.env
.env.local
.env.*.local
!.env.example

# Go
*.o
*.a
coverage.out
coverage.html

# Turbo
.turbo/

# Logs
*.log
logs/

# OS
.DS_Store
Thumbs.db

# IDE
.vscode/
.idea/
*.swp
*.swo

# Test artifacts
playwright-report/
test-results/
EOF

mkf ".env.example" << 'EOF'
# ─── Database ─────────────────────────────────────────────────────────────────
DATABASE_URL=postgres://scout:scout@localhost:5432/scout_dev?sslmode=disable
POSTGRES_DB=scout_dev
POSTGRES_USER=scout
POSTGRES_PASSWORD=scout

# ─── Cache ────────────────────────────────────────────────────────────────────
REDIS_URL=redis://localhost:6379
REDIS_PASSWORD=

# ─── Queue ────────────────────────────────────────────────────────────────────
RABBITMQ_URL=amqp://scout:scout@localhost:5672/
RABBITMQ_USER=scout
RABBITMQ_PASSWORD=scout

# ─── Auth ─────────────────────────────────────────────────────────────────────
JWT_SECRET=dev-secret-troque-em-producao-min-32-chars
JWT_EXPIRY=24h

# ─── APIs externas ────────────────────────────────────────────────────────────
API_FOOTBALL_KEY=
SPORTRADAR_KEY=

# ─── Afiliação ────────────────────────────────────────────────────────────────
BETANO_AFF_ID=
BETANO_WEBHOOK_SECRET=
BET365_AFF_ID=
BET365_WEBHOOK_SECRET=

# ─── Ads ──────────────────────────────────────────────────────────────────────
NEXT_PUBLIC_ADSENSE_CLIENT_ID=

# ─── App ──────────────────────────────────────────────────────────────────────
ENVIRONMENT=development
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_WS_URL=ws://localhost:8080
NEXT_PUBLIC_SCORES_URL=http://localhost:3000
NEXT_PUBLIC_FANTASY_URL=http://localhost:3001
EOF

mkf "turbo.json" << 'EOF'
{
  "$schema": "https://turbo.build/schema.json",
  "ui": "tui",
  "tasks": {
    "build": {
      "dependsOn": ["^build"],
      "inputs": ["$TURBO_DEFAULT$", ".env*"],
      "outputs": [".next/**", "!.next/cache/**", "dist/**"]
    },
    "dev": {
      "cache": false,
      "persistent": true
    },
    "lint": {
      "dependsOn": ["^lint"]
    },
    "type-check": {
      "dependsOn": ["^type-check"]
    },
    "test": {
      "dependsOn": ["^build"],
      "inputs": ["$TURBO_DEFAULT$"],
      "outputs": ["coverage/**"]
    },
    "test:e2e": {
      "dependsOn": ["build"],
      "cache": false
    },
    "clean": {
      "cache": false
    }
  }
}
EOF

mkf "package.json" << 'EOF'
{
  "name": "scout",
  "private": true,
  "scripts": {
    "dev":        "turbo dev",
    "build":      "turbo build",
    "lint":       "turbo lint",
    "type-check": "turbo type-check",
    "test":       "turbo test",
    "test:e2e":   "turbo test:e2e",
    "clean":      "turbo clean && rm -rf node_modules",
    "format":     "prettier --write \"**/*.{ts,tsx,md,json}\" --ignore-path .gitignore"
  },
  "devDependencies": {
    "turbo":      "^2.0.0",
    "prettier":   "^3.0.0",
    "typescript": "^5.4.0"
  },
  "workspaces": ["apps/*", "packages/*"],
  "engines": {
    "node": ">=20.0.0",
    "npm":  ">=10.0.0"
  },
  "packageManager": "npm@10.0.0"
}
EOF

# ─── Docker ───────────────────────────────────────────────────────────────────
echo ""
echo "🐳 Criando arquivos Docker..."

mkf "docker-compose.yml" << 'EOF'
services:
  postgres:
    image: postgres:16-alpine
    container_name: scout_postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: scout_dev
      POSTGRES_USER: scout
      POSTGRES_PASSWORD: scout
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U scout -d scout_dev"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    container_name: scout_redis
    restart: unless-stopped
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

  rabbitmq:
    image: rabbitmq:3.13-management-alpine
    container_name: scout_rabbitmq
    restart: unless-stopped
    environment:
      RABBITMQ_DEFAULT_USER: scout
      RABBITMQ_DEFAULT_PASS: scout
    ports:
      - "5672:5672"
      - "15672:15672"
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq
    healthcheck:
      test: ["CMD", "rabbitmq-diagnostics", "check_port_connectivity"]
      interval: 10s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:
  redis_data:
  rabbitmq_data:
EOF

mkf "apps/api/Dockerfile" << 'EOF'
# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s -extldflags '-static'" \
    -o /bin/api ./cmd/server

# Final stage
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /bin/api /bin/api
EXPOSE 8080
ENTRYPOINT ["/bin/api"]
EOF

# ─── Go: apps/api ─────────────────────────────────────────────────────────────
echo ""
echo "🐹 Criando arquivos Go..."

mkf "apps/api/go.mod" << 'EOF'
module github.com/scout-app/api

go 1.23

require (
	github.com/go-chi/chi/v5 v5.1.0
	github.com/jackc/pgx/v5 v5.6.0
	github.com/redis/go-redis/v9 v9.6.0
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/stretchr/testify v1.9.0
	github.com/testcontainers/testcontainers-go v0.33.0
	golang.org/x/crypto v0.26.0
)
EOF

mkf "apps/api/cmd/server/main.go" << 'EOF'
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := loadConfig()

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))
	// TODO: r.Use(middleware.SecurityHeaders)
	// TODO: r.Use(middleware.RateLimit)
	// TODO: r.Use(middleware.CORS)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","version":"0.1.0"}`)
	})

	// TODO: montar rotas por domínio
	// r.Mount("/v1/sports",       sportHandler.Routes())
	// r.Mount("/v1/matches",      matchHandler.Routes())
	// r.Mount("/v1/standings",    standingsHandler.Routes())
	// r.Mount("/v1/competitions", competitionHandler.Routes())
	// r.Mount("/v1/fantasy",      fantasyHandler.Routes())
	// r.Mount("/v1/affiliate",    affiliateHandler.Routes())
	// r.Mount("/v1/auth",         authHandler.Routes())
	// r.Handle("/ws",             wsHub.Handler())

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
}

func loadConfig() config {
	return config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://scout:scout@localhost:5432/scout_dev?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://scout:scout@localhost:5672/"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		JWTExpiry:   getEnv("JWT_EXPIRY", "24h"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
EOF

mkf "apps/api/internal/domain/errors.go" << 'EOF'
package domain

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrRateLimited        = errors.New("rate limited")
	ErrInvalidInput       = errors.New("invalid input")
	ErrConflict           = errors.New("conflict")
	ErrInternalServer     = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service unavailable")
)

func Wrap(err error, msg string) error {
	return fmt.Errorf("%s: %w", msg, err)
}
EOF

mkf "apps/api/internal/domain/sport.go" << 'EOF'
package domain

import "time"

type Sport struct {
	ID     string         `json:"id"`
	Slug   string         `json:"slug"`
	Name   string         `json:"name"`
	Config map[string]any `json:"config"`
}

type TeamColors struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
}

type Team struct {
	ID          string         `json:"id"`
	SportID     string         `json:"sport_id"`
	Name        string         `json:"name"`
	Abbr        string         `json:"abbr"`
	Colors      TeamColors     `json:"colors"`
	CrestURL    string         `json:"crest_url"`
	FoundedYear *int           `json:"founded_year,omitempty"`
	Arena       string         `json:"arena,omitempty"`
	ExternalIDs map[string]any `json:"external_ids,omitempty"`
}

type Athlete struct {
	ID            string         `json:"id"`
	SportID       string         `json:"sport_id"`
	CurrentTeamID *string        `json:"current_team_id,omitempty"`
	Name          string         `json:"name"`
	Position      string         `json:"position"`
	PhotoURL      string         `json:"photo_url,omitempty"`
	ExternalIDs   map[string]any `json:"external_ids,omitempty"`
}

type MatchStatus string

const (
	MatchStatusScheduled MatchStatus = "scheduled"
	MatchStatusLive      MatchStatus = "live"
	MatchStatusHalftime  MatchStatus = "halftime"
	MatchStatusFinished  MatchStatus = "finished"
	MatchStatusPostponed MatchStatus = "postponed"
	MatchStatusCancelled MatchStatus = "cancelled"
)

type MatchEventType string

const (
	// Futebol
	EventGoal      MatchEventType = "goal"
	EventOwnGoal   MatchEventType = "own_goal"
	EventYellow    MatchEventType = "yellow"
	EventRed       MatchEventType = "red"
	EventSub       MatchEventType = "sub"
	EventPenalty   MatchEventType = "penalty_goal"
	EventFullTime  MatchEventType = "full_time"
	EventHalfTime  MatchEventType = "half_time"
	// Baseball
	EventHomeRun   MatchEventType = "homerun"
	EventGrandSlam MatchEventType = "grand_slam"
	EventRunScored MatchEventType = "run_scored"
	EventStrikeout MatchEventType = "strikeout"
	EventInningEnd MatchEventType = "inning_end"
	// Hockey
	EventHatTrick    MatchEventType = "hat_trick"
	EventPenaltyShot MatchEventType = "penalty_shot_goal"
	EventPeriodEnd   MatchEventType = "period_end"
	// Cricket
	EventSix    MatchEventType = "six"
	EventFour   MatchEventType = "four"
	EventWicket MatchEventType = "wicket"
	EventRun    MatchEventType = "run"
)

type Match struct {
	ID            string         `json:"id"`
	SportID       string         `json:"sport_id"`
	CompetitionID string         `json:"competition_id"`
	StageID       string         `json:"stage_id"`
	HomeTeamID    string         `json:"home_team_id"`
	AwayTeamID    string         `json:"away_team_id"`
	ScheduledAt   time.Time      `json:"scheduled_at"`
	Status        MatchStatus    `json:"status"`
	Score         map[string]any `json:"score"`
	Clock         map[string]any `json:"clock"`
	Stats         map[string]any `json:"stats,omitempty"`
	ExternalID    string         `json:"external_id,omitempty"`
	SeriesID      *string        `json:"series_id,omitempty"`
	HomeTeam      *Team          `json:"home_team,omitempty"`
	AwayTeam      *Team          `json:"away_team,omitempty"`
	Events        []MatchEvent   `json:"events,omitempty"`
}

type MatchEvent struct {
	ID            string         `json:"id"`
	MatchID       string         `json:"match_id"`
	AthleteID     *string        `json:"athlete_id,omitempty"`
	TeamID        string         `json:"team_id"`
	Type          MatchEventType `json:"type"`
	ClockSnapshot map[string]any `json:"clock_snapshot"`
	Payload       map[string]any `json:"payload,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	Team          *Team          `json:"team,omitempty"`
	Athlete       *Athlete       `json:"athlete,omitempty"`
}
EOF

mkf "apps/api/internal/middleware/security.go" << 'EOF'
package middleware

import "net/http"

// SecurityHeaders adiciona headers de segurança a todas as respostas.
// Deve ser o primeiro middleware na cadeia após RequestID.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' https://pagead2.googlesyndication.com; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: https://cdn.scout.app; "+
				"connect-src 'self' wss://api.scout.app; "+
				"frame-ancestors 'none'",
		)
		next.ServeHTTP(w, r)
	})
}
EOF

mkf "apps/api/internal/middleware/security_test.go" << 'EOF'
package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/scout-app/api/internal/middleware"
)

func TestSecurityHeaders(t *testing.T) {
	handler := middleware.SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	tests := []struct{ header, want string }{
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{"X-XSS-Protection", "1; mode=block"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			assert.Equal(t, tt.want, w.Header().Get(tt.header))
		})
	}

	t.Run("HSTS present", func(t *testing.T) {
		assert.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
	})
	t.Run("CSP has frame-ancestors none", func(t *testing.T) {
		assert.Contains(t, w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")
	})
	t.Run("CSP has no unsafe-eval", func(t *testing.T) {
		assert.NotContains(t, w.Header().Get("Content-Security-Policy"), "unsafe-eval")
	})
}
EOF

# ─── Go: apps/workers ────────────────────────────────────────────────────────
mkf "apps/workers/go.mod" << 'EOF'
module github.com/scout-app/workers

go 1.23

require (
	github.com/jackc/pgx/v5 v5.6.0
	github.com/redis/go-redis/v9 v9.6.0
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/google/uuid v1.6.0
)
EOF

mkf "apps/workers/standings/worker.go" << 'EOF'
package standings

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Worker processa eventos de partida e recalcula a classificação.
// Idempotente: processar a mesma mensagem duas vezes não gera estado incorreto.
type Worker struct {
	// TODO: injetar service e repository
}

func (w *Worker) Process(ctx context.Context, msg amqp.Delivery) error {
	var event map[string]any
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		slog.Error("standings: malformed message", "error", err)
		msg.Nack(false, false) // dead letter, sem retry
		return err
	}

	// TODO: implementar recálculo
	// 1. Ler points_config e standings_rule do stage
	// 2. Recalcular W/L/OTW/OTL/PTS/GF/GA/GD para os dois times
	// 3. Aplicar tiebreakers
	// 4. Atualizar rank_overall e rank_in_group para TODOS os times do stage
	// 5. Avaliar clinched via magic number
	// 6. Determinar zone_id com base em standing_zones
	// 7. Publicar update via Redis pub/sub

	msg.Ack(false)
	return nil
}
EOF

mkf "apps/workers/fantasy/worker.go" << 'EOF'
package fantasy

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Worker processa eventos de partida e recalcula pontuação de fantasy.
// Idempotente: usa event.id como chave de deduplicação no Redis.
type Worker struct {
	// TODO: injetar service e repository
}

func (w *Worker) Process(ctx context.Context, msg amqp.Delivery) error {
	var event map[string]any
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		slog.Error("fantasy: malformed message", "error", err)
		msg.Nack(false, false)
		return err
	}

	// TODO: implementar scoring
	// 1. Buscar ligas ativas do esporte
	// 2. Para cada liga: ler scoring_rules
	// 3. Para cada liga: buscar rosters com o atleta do evento
	// 4. Calcular pts = scoring_rules[event.type]
	// 5. Upsert em fantasy_scores com breakdown auditável
	// 6. Publicar update de confronto semanal via Redis pub/sub

	msg.Ack(false)
	return nil
}
EOF

# ─── Frontend: apps/scores ────────────────────────────────────────────────────
echo ""
echo "⚛️  Criando arquivos Next.js..."

mkf "apps/scores/package.json" << 'EOF'
{
  "name": "@scout/scores",
  "version": "0.1.0",
  "private": true,
  "scripts": {
    "dev":          "next dev -p 3000",
    "build":        "next build",
    "start":        "next start",
    "lint":         "next lint",
    "type-check":   "tsc --noEmit",
    "test":         "vitest run",
    "test:watch":   "vitest",
    "test:coverage":"vitest run --coverage",
    "test:e2e":     "playwright test",
    "clean":        "rm -rf .next out"
  },
  "dependencies": {
    "@scout/ui":     "*",
    "@scout/shared": "*",
    "next":          "15.0.0",
    "react":         "^19.0.0",
    "react-dom":     "^19.0.0",
    "@tanstack/react-query": "^5.0.0",
    "zustand":       "^5.0.0",
    "clsx":          "^2.0.0",
    "tailwind-merge":"^2.0.0"
  },
  "devDependencies": {
    "@scout/config":              "*",
    "@types/react":               "^19.0.0",
    "@types/react-dom":           "^19.0.0",
    "@testing-library/react":     "^16.0.0",
    "@testing-library/user-event":"^14.0.0",
    "@playwright/test":           "^1.45.0",
    "@vitejs/plugin-react":       "^4.0.0",
    "vitest":                     "^2.0.0",
    "@vitest/coverage-v8":        "^2.0.0",
    "jsdom":                      "^25.0.0",
    "typescript":                 "^5.4.0"
  }
}
EOF

mkf "apps/scores/next.config.ts" << 'EOF'
import type { NextConfig } from "next";

const securityHeaders = [
  { key: "X-DNS-Prefetch-Control",  value: "on" },
  { key: "X-Frame-Options",         value: "DENY" },
  { key: "X-Content-Type-Options",  value: "nosniff" },
  { key: "Referrer-Policy",         value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy",      value: "camera=(), microphone=(), geolocation=()" },
  { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preload" },
  {
    key: "Content-Security-Policy",
    value: [
      "default-src 'self'",
      "script-src 'self' https://pagead2.googlesyndication.com",
      "style-src 'self' 'unsafe-inline'",
      "img-src 'self' data: https://cdn.scout.app",
      "connect-src 'self' wss://api.scout.app https://api.scout.app",
      "frame-src https://googleads.g.doubleclick.net",
      "frame-ancestors 'none'",
    ].join("; "),
  },
];

const nextConfig: NextConfig = {
  async headers() {
    return [{ source: "/(.*)", headers: securityHeaders }];
  },
  images: {
    remotePatterns: [{ protocol: "https", hostname: "cdn.scout.app" }],
  },
  experimental: { ppr: true },
};

export default nextConfig;
EOF

mkf "apps/scores/app/globals.css" << 'EOF'
@tailwind base;
@tailwind components;
@tailwind utilities;

/* ─── Tokens Scout ─────────────────────────────────────────────────────────── */
:root {
  --color-carbon: #0e1117;
  --color-ink:    #141b22;
  --color-slate:  #1c2730;
  --color-signal: #00c896;
  --color-live:   #00e8b0;
  --color-alert:  #ff4d4d;
  --color-gold:   #facc15;
  --color-frost:  #e8eaf0;
  --color-blue:   #378add;
  --color-purple: #c084fc;
  --color-orange: #ff8a4c;
  --font-sans: "Inter", system-ui, -apple-system, sans-serif;
}

* { box-sizing: border-box; margin: 0; padding: 0; }

body {
  background-color: var(--color-carbon);
  color: var(--color-frost);
  font-family: var(--font-sans);
  -webkit-font-smoothing: antialiased;
}

@keyframes live-pulse   { 0%,100%{opacity:1} 50%{opacity:.3} }
@keyframes timer-blink  { 0%,100%{opacity:1} 50%{opacity:.5} }
@keyframes odd-flash-up   { 0%{background-color:rgba(0,200,150,.3)} 100%{background-color:transparent} }
@keyframes odd-flash-down { 0%{background-color:rgba(255,77,77,.3)}  100%{background-color:transparent} }

.animate-live-pulse  { animation: live-pulse  1.4s ease-in-out infinite; }
.animate-timer-blink { animation: timer-blink 0.8s ease-in-out infinite; }
.animate-odd-up      { animation: odd-flash-up   500ms ease; }
.animate-odd-down    { animation: odd-flash-down 500ms ease; }

@media (prefers-reduced-motion: reduce) {
  .animate-live-pulse, .animate-timer-blink,
  .animate-odd-up, .animate-odd-down { animation: none; }
  .celebration-burst { display: none; }
}
EOF

mkf "apps/scores/app/layout.tsx" << 'EOF'
import type { Metadata } from "next";
import { Inter } from "next/font/google";
import { getUser } from "@/lib/auth";
import "@/app/globals.css";

const inter = Inter({ subsets: ["latin"], variable: "--font-sans", display: "swap" });

export const metadata: Metadata = {
  title: { template: "%s | Scout", default: "Scout — Dados esportivos ao vivo" },
  description: "Placar ao vivo, histórico completo e odds integradas para todos os esportes.",
  metadataBase: new URL(process.env.NEXT_PUBLIC_SCORES_URL ?? "https://scores.scout.app"),
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const user = await getUser();
  const showAds = !user || user.subscription_tier === "free";

  return (
    <html lang="pt-BR" className={inter.variable}>
      <head>
        {showAds && process.env.NEXT_PUBLIC_ADSENSE_CLIENT_ID && (
          <script
            async
            src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"
            data-ad-client={process.env.NEXT_PUBLIC_ADSENSE_CLIENT_ID}
          />
        )}
      </head>
      <body className="bg-carbon text-frost antialiased">{children}</body>
    </html>
  );
}
EOF

mkf "apps/scores/app/page.tsx" << 'EOF'
// TODO: Live feed — lista de partidas ao vivo com cards colapsáveis
export default function HomePage() {
  return (
    <main>
      <p style={{ padding: "2rem", color: "var(--color-signal)" }}>
        Scout — Live Feed (em construção)
      </p>
    </main>
  );
}
EOF

mkf "apps/scores/lib/auth.ts" << 'EOF'
import { cookies } from "next/headers";
import type { User } from "@scout/shared/types";

// Lê o usuário autenticado a partir do cookie HttpOnly.
// Retorna null para usuários anônimos — nunca lança exceção.
export async function getUser(): Promise<User | null> {
  const cookieStore = await cookies();
  const token = cookieStore.get("scout_token")?.value;
  if (!token) return null;

  try {
    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/v1/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      next: { revalidate: 60 },
    });
    if (!res.ok) return null;
    return res.json();
  } catch {
    return null;
  }
}
EOF

mkf "apps/scores/lib/ws.ts" << 'EOF'
"use client";
import { useEffect, useState } from "react";

// Hook para receber updates ao vivo de uma partida via WebSocket.
// Reconecta automaticamente após 3s em caso de desconexão.
export function useLiveMatch<T>(matchId: string) {
  const [data, setData] = useState<T | null>(null);

  useEffect(() => {
    let ws: WebSocket;
    let timer: ReturnType<typeof setTimeout>;

    function connect() {
      ws = new WebSocket(
        `${process.env.NEXT_PUBLIC_WS_URL}/matches/${matchId}`
      );
      ws.onmessage = (e) => setData(JSON.parse(e.data));
      ws.onclose = () => { timer = setTimeout(connect, 3000); };
    }

    connect();
    return () => { clearTimeout(timer); ws?.close(); };
  }, [matchId]);

  return data;
}
EOF

# ─── apps/fantasy ─────────────────────────────────────────────────────────────
mkf "apps/fantasy/package.json" << 'EOF'
{
  "name": "@scout/fantasy",
  "version": "0.1.0",
  "private": true,
  "scripts": {
    "dev":        "next dev -p 3001",
    "build":      "next build",
    "start":      "next start",
    "lint":       "next lint",
    "type-check": "tsc --noEmit",
    "test":       "vitest run",
    "test:e2e":   "playwright test",
    "clean":      "rm -rf .next out"
  },
  "dependencies": {
    "@scout/ui":     "*",
    "@scout/shared": "*",
    "next":          "15.0.0",
    "react":         "^19.0.0",
    "react-dom":     "^19.0.0",
    "zustand":       "^5.0.0",
    "clsx":          "^2.0.0"
  },
  "devDependencies": {
    "@scout/config":          "*",
    "@types/react":           "^19.0.0",
    "@types/react-dom":       "^19.0.0",
    "@testing-library/react": "^16.0.0",
    "@playwright/test":       "^1.45.0",
    "vitest":                 "^2.0.0",
    "typescript":             "^5.4.0"
  }
}
EOF

mkf "apps/fantasy/app/page.tsx" << 'EOF'
// TODO: Dashboard de ligas do usuário
export default function FantasyHomePage() {
  return (
    <main>
      <p style={{ padding: "2rem", color: "var(--color-gold)" }}>
        Scout Fantasy (em construção)
      </p>
    </main>
  );
}
EOF

# ─── packages/ ────────────────────────────────────────────────────────────────
echo ""
echo "📦 Criando packages..."

mkf "packages/shared/types/index.ts" << 'EOF'
export type MatchStatus = "scheduled"|"live"|"halftime"|"finished"|"postponed"|"cancelled";
export type MatchEventType =
  | "goal"|"own_goal"|"yellow"|"red"|"sub"|"penalty_goal"|"full_time"|"half_time"
  | "homerun"|"grand_slam"|"run_scored"|"strikeout"|"inning_end"
  | "hat_trick"|"penalty_shot_goal"|"period_end"
  | "six"|"four"|"wicket"|"run";

export type CelebrationIntensity = "max"|"high"|"medium";
export type SubscriptionTier = "free"|"pro";

export interface TeamColors { primary: string; secondary: string; }

export interface Team {
  id: string; sport_id: string; name: string; abbr: string;
  colors: TeamColors; crest_url: string; arena?: string;
}

export interface Athlete {
  id: string; sport_id: string; current_team_id?: string;
  name: string; position: string; photo_url?: string;
}

export interface Match {
  id: string; sport_id: string; competition_id: string; stage_id: string;
  home_team_id: string; away_team_id: string; scheduled_at: string;
  status: MatchStatus; score: Record<string,unknown>; clock: Record<string,unknown>;
  stats?: Record<string,unknown>; series_id?: string;
  home_team?: Team; away_team?: Team; events?: MatchEvent[];
}

export interface MatchEvent {
  id: string; match_id: string; athlete_id?: string; team_id: string;
  type: MatchEventType; clock_snapshot: Record<string,unknown>;
  payload?: Record<string,unknown>; created_at: string;
  team?: Team; athlete?: Athlete;
}

export interface Standing {
  id: string; stage_id: string; team_id: string;
  group_id?: string; division_id?: string;
  rank_overall: number; rank_in_group?: number; seed?: number;
  mp: number; w: number; otw?: number; otl?: number; l: number;
  pts: number; gf: number; ga: number; gd: number;
  form: string[]; clinched?: "playoff"|"division"|"conference"|"bye";
  zone_id?: string; wc_rank?: number; bracket_partition?: string;
  extra_stats?: Record<string,unknown>; team?: Team;
}

export interface CelebrationEvent {
  intensity: CelebrationIntensity;
  labels: Record<string, string>;
}

export interface User {
  id: string; email: string;
  subscription_tier: SubscriptionTier;
  ads_enabled: boolean; country_code: string;
}

export interface FantasyTeam {
  id: string; league_id: string; user_id: string;
  name: string; colors: TeamColors; crest_preset: string;
  waiver_priority: number; faab_budget: number; season: number;
}
EOF

mkf "packages/shared/package.json" << 'EOF'
{
  "name": "@scout/shared",
  "version": "0.1.0",
  "private": true,
  "main": "./types/index.ts",
  "types": "./types/index.ts"
}
EOF

mkf "packages/ui/package.json" << 'EOF'
{
  "name": "@scout/ui",
  "version": "0.1.0",
  "private": true,
  "main": "./components/index.ts",
  "devDependencies": {
    "typescript": "^5.4.0"
  }
}
EOF

mkf "packages/ui/components/index.ts" << 'EOF'
// Design system Scout — exporta todos os componentes compartilhados
// TODO: adicionar componentes conforme forem criados
// export { MatchCard }    from "./match-card";
// export { OddsWidget }   from "./odds-widget";
// export { Celebration }  from "./celebration";
// export { LiveDot }      from "./live-dot";
EOF

mkf "packages/config/package.json" << 'EOF'
{
  "name": "@scout/config",
  "version": "0.1.0",
  "private": true,
  "main": "./tailwind.config.ts"
}
EOF

mkf "packages/config/tailwind.config.ts" << 'EOF'
import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "../../packages/ui/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        carbon: "var(--color-carbon)",
        ink:    "var(--color-ink)",
        slate:  "var(--color-slate)",
        signal: "var(--color-signal)",
        live:   "var(--color-live)",
        alert:  "var(--color-alert)",
        gold:   "var(--color-gold)",
        frost:  "var(--color-frost)",
        blue:   "var(--color-blue)",
        purple: "var(--color-purple)",
        orange: "var(--color-orange)",
      },
      fontFamily: { sans: ["var(--font-sans)", "system-ui", "sans-serif"] },
    },
  },
  plugins: [],
};

export default config;
EOF

# ─── Database ─────────────────────────────────────────────────────────────────
echo ""
echo "🗄️  Criando migrations e seeds..."

mkf "db/migrations/20250605120000_create_sports_core.sql" << 'EOF'
-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

CREATE TABLE sports (
    id     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug   TEXT NOT NULL UNIQUE,
    name   TEXT NOT NULL,
    config JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE teams (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id     UUID NOT NULL REFERENCES sports(id),
    name         TEXT NOT NULL,
    abbr         CHAR(6) NOT NULL,
    colors       JSONB NOT NULL DEFAULT '{"primary":"#1C2730","secondary":"#E8EAF0"}',
    crest_url    TEXT,
    founded_year INT,
    arena        TEXT,
    external_ids JSONB NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_teams_sport_id    ON teams(sport_id);
CREATE INDEX idx_teams_ext_ids     ON teams USING GIN(external_ids);

CREATE TABLE athletes (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id        UUID NOT NULL REFERENCES sports(id),
    current_team_id UUID REFERENCES teams(id),
    name            TEXT NOT NULL,
    position        TEXT NOT NULL,
    photo_url       TEXT,
    external_ids    JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_athletes_sport_id     ON athletes(sport_id);
CREATE INDEX idx_athletes_team         ON athletes(current_team_id);
CREATE INDEX idx_athletes_name_trgm    ON athletes USING GIN(name gin_trgm_ops);

CREATE TABLE sport_stat_schemas (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id              UUID NOT NULL UNIQUE REFERENCES sports(id),
    basic_stats_schema    JSONB NOT NULL DEFAULT '{}',
    advanced_stats_schema JSONB NOT NULL DEFAULT '{}',
    celebration_events    JSONB NOT NULL DEFAULT '{}'
);

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_teams_updated_at
    BEFORE UPDATE ON teams FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_athletes_updated_at
    BEFORE UPDATE ON athletes FOR EACH ROW EXECUTE FUNCTION update_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_athletes_updated_at ON athletes;
DROP TRIGGER IF EXISTS trg_teams_updated_at ON teams;
DROP FUNCTION IF EXISTS update_updated_at();
DROP TABLE IF EXISTS sport_stat_schemas;
DROP TABLE IF EXISTS athletes;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS sports;
DROP EXTENSION IF EXISTS "pg_trgm";
DROP EXTENSION IF EXISTS "uuid-ossp";
-- +goose StatementEnd
EOF

mkf "db/migrations/20250605120001_create_matches.sql" << 'EOF'
-- +goose Up
-- +goose StatementBegin
CREATE TABLE competitions (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id              UUID NOT NULL REFERENCES sports(id),
    name                  TEXT NOT NULL,
    slug                  TEXT NOT NULL,
    season                INT NOT NULL,
    tier                  INT NOT NULL DEFAULT 1,
    country_code          CHAR(3),
    parent_competition_id UUID REFERENCES competitions(id),
    structure_config      JSONB NOT NULL DEFAULT '{}',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(slug, season)
);
CREATE INDEX idx_competitions_sport ON competitions(sport_id);

CREATE TABLE competition_stages (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    competition_id   UUID NOT NULL REFERENCES competitions(id),
    name             TEXT NOT NULL,
    slug             TEXT NOT NULL,
    stage_type       TEXT NOT NULL CHECK (stage_type IN (
                         'league','knockout','two_leg','group',
                         'playoff','play_in','wild_card','qualifying'
                     )),
    "order"          INT NOT NULL DEFAULT 1,
    groups_config    JSONB,
    divisions_config JSONB,
    paths_config     JSONB,
    points_config    JSONB NOT NULL DEFAULT '{"win":3,"draw":1,"loss":0}',
    standings_rule   JSONB NOT NULL DEFAULT '{"tiebreaker_order":["points","wins","gd","gf"]}',
    bye_week_seeds   INT[],
    starts_at        DATE,
    ends_at          DATE,
    status           TEXT NOT NULL DEFAULT 'upcoming'
                         CHECK (status IN ('upcoming','active','completed'))
);
CREATE INDEX idx_stages_competition ON competition_stages(competition_id);

CREATE TABLE matches (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sport_id       UUID NOT NULL REFERENCES sports(id),
    competition_id UUID NOT NULL REFERENCES competitions(id),
    stage_id       UUID NOT NULL REFERENCES competition_stages(id),
    home_team_id   UUID NOT NULL REFERENCES teams(id),
    away_team_id   UUID NOT NULL REFERENCES teams(id),
    scheduled_at   TIMESTAMPTZ NOT NULL,
    status         TEXT NOT NULL DEFAULT 'scheduled'
                       CHECK (status IN (
                           'scheduled','live','halftime',
                           'finished','postponed','cancelled'
                       )),
    score          JSONB NOT NULL DEFAULT '{"home":0,"away":0}',
    clock          JSONB NOT NULL DEFAULT '{}',
    stats          JSONB NOT NULL DEFAULT '{}',
    external_id    TEXT,
    series_id      UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_matches_sport       ON matches(sport_id);
CREATE INDEX idx_matches_competition ON matches(competition_id);
CREATE INDEX idx_matches_stage       ON matches(stage_id);
CREATE INDEX idx_matches_scheduled   ON matches(scheduled_at);
CREATE INDEX idx_matches_home        ON matches(home_team_id);
CREATE INDEX idx_matches_away        ON matches(away_team_id);
CREATE INDEX idx_matches_live        ON matches(status, scheduled_at)
    WHERE status IN ('live','halftime');

CREATE TRIGGER trg_matches_updated_at
    BEFORE UPDATE ON matches FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE match_events (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id       UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    athlete_id     UUID REFERENCES athletes(id),
    team_id        UUID NOT NULL REFERENCES teams(id),
    type           TEXT NOT NULL,
    clock_snapshot JSONB NOT NULL DEFAULT '{}',
    payload        JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_events_match      ON match_events(match_id);
CREATE INDEX idx_events_type       ON match_events(type);
CREATE INDEX idx_events_created_at ON match_events(created_at);
CREATE INDEX idx_events_athlete    ON match_events(athlete_id) WHERE athlete_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_events_athlete;
DROP INDEX IF EXISTS idx_events_created_at;
DROP INDEX IF EXISTS idx_events_type;
DROP INDEX IF EXISTS idx_events_match;
DROP TABLE IF EXISTS match_events;
DROP TRIGGER IF EXISTS trg_matches_updated_at ON matches;
DROP INDEX IF EXISTS idx_matches_live;
DROP INDEX IF EXISTS idx_matches_away;
DROP INDEX IF EXISTS idx_matches_home;
DROP INDEX IF EXISTS idx_matches_scheduled;
DROP INDEX IF EXISTS idx_matches_stage;
DROP INDEX IF EXISTS idx_matches_competition;
DROP INDEX IF EXISTS idx_matches_sport;
DROP TABLE IF EXISTS matches;
DROP INDEX IF EXISTS idx_stages_competition;
DROP TABLE IF EXISTS competition_stages;
DROP INDEX IF EXISTS idx_competitions_sport;
DROP TABLE IF EXISTS competitions;
-- +goose StatementEnd
EOF

mkf "db/seeds/brasileirao_2025.sql" << 'EOF'
-- Seed: Brasileirão Série A 2025
-- Uso: psql $DATABASE_URL -f db/seeds/brasileirao_2025.sql

INSERT INTO sports (id, slug, name, config) VALUES (
    'a0000000-0000-0000-0000-000000000001', 'football', 'Futebol',
    '{"positions":["GK","CB","LB","RB","DM","CM","AM","LW","RW","ST"],"periods":2,"period_duration_minutes":45}'
) ON CONFLICT (slug) DO NOTHING;

INSERT INTO sport_stat_schemas (sport_id, basic_stats_schema, advanced_stats_schema, celebration_events)
VALUES (
    'a0000000-0000-0000-0000-000000000001',
    '{"mp":"matches played","w":"wins","d":"draws","l":"losses","gf":"goals for","ga":"goals against","gd":"goal difference","pts":"points"}',
    '{"xg":"expected goals","xga":"expected goals against","ppda":"passes per defensive action","possession":"possession %"}',
    '{
      "goal":        {"intensity":"max",    "labels":{"pt-BR":"GOL!",         "en-US":"GOAL!",      "es":"¡GOL!"}},
      "own_goal":    {"intensity":"max",    "labels":{"pt-BR":"GOL CONTRA!",  "en-US":"OWN GOAL!",  "es":"¡AUTOGOL!"}},
      "penalty_goal":{"intensity":"max",    "labels":{"pt-BR":"PÊNALTI!",     "en-US":"PENALTY!",   "es":"¡PENAL!"}},
      "red":         {"intensity":"medium", "labels":{"pt-BR":"EXPULSO",      "en-US":"RED CARD",   "es":"EXPULSADO"}}
    }'
) ON CONFLICT (sport_id) DO NOTHING;

INSERT INTO competitions (id, sport_id, name, slug, season, tier, country_code, structure_config) VALUES (
    'b0000000-0000-0000-0000-000000000001',
    'a0000000-0000-0000-0000-000000000001',
    'Brasileirão Série A', 'brasileirao-serie-a', 2025, 1, 'BRA',
    '{"has_conferences":false,"has_divisions":false,"tiebreaker_order":["points","wins","gd","gf","h2h","fairplay"]}'
) ON CONFLICT (slug, season) DO NOTHING;

INSERT INTO competition_stages (id, competition_id, name, slug, stage_type, "order", points_config, standings_rule, starts_at, ends_at, status)
VALUES (
    'c0000000-0000-0000-0000-000000000001',
    'b0000000-0000-0000-0000-000000000001',
    'Temporada Regular', 'regular-season', 'league', 1,
    '{"win":3,"draw":1,"loss":0}',
    '{"tiebreaker_order":["points","wins","gd","gf","h2h","fairplay"]}',
    '2025-03-29', '2025-12-07', 'active'
) ON CONFLICT DO NOTHING;

INSERT INTO teams (id, sport_id, name, abbr, colors, crest_url, external_ids) VALUES
    ('d0000001-0000-0000-0000-000000000001','a0000000-0000-0000-0000-000000000001','Flamengo',    'FLA','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000002','a0000000-0000-0000-0000-000000000001','Palmeiras',   'PAL','{"primary":"#006437","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000003','a0000000-0000-0000-0000-000000000001','Atlético-MG', 'CAM','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000004','a0000000-0000-0000-0000-000000000001','Botafogo',    'BOT','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000005','a0000000-0000-0000-0000-000000000001','Fluminense',  'FLU','{"primary":"#9B1F2E","secondary":"#3D5A35"}','','{}'),
    ('d0000001-0000-0000-0000-000000000006','a0000000-0000-0000-0000-000000000001','São Paulo',   'SAO','{"primary":"#E2231A","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000007','a0000000-0000-0000-0000-000000000001','Corinthians', 'COR','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000008','a0000000-0000-0000-0000-000000000001','Internacional','INT','{"primary":"#CC0000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000009','a0000000-0000-0000-0000-000000000001','Grêmio',      'GRE','{"primary":"#0C3E8B","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000010','a0000000-0000-0000-0000-000000000001','Vasco',       'VAS','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000011','a0000000-0000-0000-0000-000000000001','Cruzeiro',    'CRU','{"primary":"#0D3692","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000012','a0000000-0000-0000-0000-000000000001','Bahia',       'BAH','{"primary":"#0038A8","secondary":"#E4002B"}','','{}'),
    ('d0000001-0000-0000-0000-000000000013','a0000000-0000-0000-0000-000000000001','Fortaleza',   'FOR','{"primary":"#0A2966","secondary":"#CC0000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000014','a0000000-0000-0000-0000-000000000001','Athletico-PR','CAP','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000015','a0000000-0000-0000-0000-000000000001','Bragantino',  'RBB','{"primary":"#E60000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000016','a0000000-0000-0000-0000-000000000001','Criciúma',    'CRI','{"primary":"#F5C400","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000017','a0000000-0000-0000-0000-000000000001','Juventude',   'JUV','{"primary":"#007A33","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000018','a0000000-0000-0000-0000-000000000001','Vitória',     'VIT','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000019','a0000000-0000-0000-0000-000000000001','Atlético-GO', 'ACG','{"primary":"#E60000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000020','a0000000-0000-0000-0000-000000000001','Cuiabá',      'CUI','{"primary":"#FFD700","secondary":"#008000"}','','{}')
ON CONFLICT DO NOTHING;
EOF

# ─── CI/CD ────────────────────────────────────────────────────────────────────
echo ""
echo "⚙️  Criando CI/CD..."

mkf ".github/workflows/ci.yml" << 'EOF'
name: CI

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main, develop]

jobs:
  backend:
    name: Backend (Go)
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16-alpine
        env:
          POSTGRES_DB: scout_test
          POSTGRES_USER: scout
          POSTGRES_PASSWORD: scout
        ports: ["5432:5432"]
        options: --health-cmd pg_isready --health-interval 5s --health-timeout 5s --health-retries 5
      redis:
        image: redis:7-alpine
        ports: ["6379:6379"]
        options: --health-cmd "redis-cli ping" --health-interval 5s --health-timeout 3s --health-retries 5
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23", cache-dependency-path: apps/api/go.sum }
      - name: go vet
        working-directory: apps/api
        run: go vet ./...
      - uses: golangci/golangci-lint-action@v6
        with: { working-directory: apps/api, version: latest }
      - name: Unit tests
        working-directory: apps/api
        run: go test -race -coverprofile=coverage.out ./...
      - name: Integration tests
        working-directory: apps/api
        env:
          DATABASE_URL: postgres://scout:scout@localhost:5432/scout_test?sslmode=disable
          REDIS_URL: redis://localhost:6379
        run: go test -race -tags integration ./test/...
      - uses: securego/gosec@master
        with: { args: ./apps/api/... }

  frontend:
    name: Frontend (Next.js)
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20", cache: "npm" }
      - run: npm ci
      - run: npm run type-check
      - run: npm run lint
      - run: npm run test --workspace=apps/scores
      - run: npm run test --workspace=apps/fantasy
      - run: npm run build
        env:
          NEXT_PUBLIC_API_URL: http://localhost:8080
          NEXT_PUBLIC_WS_URL: ws://localhost:8080

  e2e:
    name: E2E (Playwright)
    runs-on: ubuntu-latest
    needs: [backend, frontend]
    if: github.base_ref == 'main'
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20", cache: "npm" }
      - run: npm ci
      - run: npx playwright install --with-deps chromium
      - run: npm run test:e2e --workspace=apps/scores
      - uses: actions/upload-artifact@v4
        if: failure()
        with:
          name: playwright-report
          path: apps/scores/playwright-report/
          retention-days: 7
EOF

# ─── ADRs ─────────────────────────────────────────────────────────────────────
mkf "docs/adr/001-go-over-rust.md" << 'EOF'
# ADR 001 — Go em vez de Rust para o backend

**Status:** Aceito

## Contexto
Scout tem lógica de negócio complexa (bracket NHL, standings, fantasy scoring) que
exige iteração rápida. Precisa de alta concorrência para WebSocket e workers.

## Decisão
Go. Goroutines são ideais para o padrão de concorrência do Scout. A velocidade de
desenvolvimento é superior à do Rust para iteração em regras de negócio complexas.
Performance de Go vs Rust neste workload é irrelevante — ambos são rápidos o suficiente.

## Consequências
- Menor barreira de entrada para novos contribuidores
- Ecossistema maduro: pgx, go-redis, amqp091-go
- Abre mão do rigor do borrow checker (compensado por -race e testes)
EOF

mkf "docs/adr/002-nextjs-over-angular.md" << 'EOF'
# ADR 002 — Next.js em vez de Angular para o frontend

**Status:** Aceito

## Contexto
Scout depende de SEO orgânico para o funil de afiliação (páginas de H2H e histórico
ranqueando no Google). Precisa de um design system rico com componentes prontos.

## Decisão
Next.js 15 com App Router. SSR nativo para páginas de histórico (SEO), client
components para live scores. Shadcn/ui como base de componentes.

## Consequências
- SEO de primeira classe sem configuração extra
- Curva de aprendizado se vindo do Angular
- Angular permanece no projeto Oman (B2B sem necessidade de SEO)
EOF

mkf "docs/adr/003-event-driven-standings.md" << 'EOF'
# ADR 003 — Standings e Fantasy Scores calculados por worker, nunca on-the-fly

**Status:** Aceito

## Contexto
Com múltiplos jogos simultâneos, calcular standings em query ad-hoc seria lento e
inconsistente. Fantasy scores com N ligas × M atletas × P eventos seria inviável.

## Decisão
Toda atualização de placar publica um evento em RabbitMQ. Workers independentes
processam e persistem standings e fantasy_scores. Leitura é sempre O(1).

## Consequências
- Latência de atualização: ~1-2s após o evento (aceitável)
- Workers devem ser idempotentes
- Complexidade de infraestrutura aumenta (RabbitMQ obrigatório)
EOF

# ─── Finalização ──────────────────────────────────────────────────────────────
echo ""
echo "✅ Scaffolding completo!"
echo ""
echo "Próximos passos:"
echo "  1. cd $ROOT"
echo "  2. cp .env.example .env  (e preencher as variáveis)"
echo "  3. docker-compose up -d"
echo "  4. go install github.com/pressly/goose/v3/cmd/goose@latest"
echo "  5. goose -dir db/migrations postgres \"\$DATABASE_URL\" up"
echo "  6. psql \$DATABASE_URL -f db/seeds/brasileirao_2025.sql"
echo "  7. npm install"
echo "  8. npm run dev"
echo ""
echo "Estrutura criada em: $ROOT"
