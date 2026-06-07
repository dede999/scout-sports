# SKILL.md — Scout Backend (Go)

Instruções para sessões de desenvolvimento no backend do Scout.
Leia este arquivo inteiro antes de escrever qualquer código.

---

## Contexto do projeto

- Working directory: `/Volumes/KINGSTON/Projects/sports_app`
- Backend em: `apps/api/` e `apps/workers/`
- Go 1.23+, Chi router, pgx v5, go-redis v9, amqp091-go
- Banco: PostgreSQL 16. Migrations com goose em `db/migrations/`
- Fila: RabbitMQ. Cache/pub-sub: Redis
- Ver `CLAUDE.md` na raiz para schema completo, regras de negócio e arquitetura

---

## Estrutura interna do apps/api

```
apps/api/
├── cmd/
│   └── server/
│       └── main.go           # entry point — wiring de dependências
├── internal/
│   ├── handler/              # HTTP handlers — um arquivo por domínio
│   │   ├── match.go
│   │   ├── standings.go
│   │   ├── fantasy.go
│   │   └── affiliate.go
│   ├── middleware/           # auth, rate_limit, cors, security_headers, request_id
│   ├── service/              # regras de negócio — sem acesso direto ao DB
│   │   ├── standings.go      # lógica de recálculo, zones, clinch
│   │   ├── bracket.go        # lógica de bracket NHL divisional_parallel
│   │   ├── fantasy.go        # scoring, draft, waiver
│   │   └── affiliate.go      # geração de aff_tag, registro de click
│   ├── repository/           # queries pgx — sem lógica de negócio
│   │   ├── match.go
│   │   ├── standings.go
│   │   └── fantasy.go
│   ├── domain/               # tipos de domínio compartilhados
│   │   ├── match.go
│   │   ├── sport.go
│   │   └── errors.go
│   └── ws/                   # WebSocket hub e broadcast
│       ├── hub.go
│       └── client.go
├── pkg/
│   ├── jwt/                  # geração e validação de tokens
│   ├── pagination/           # cursor-based pagination
│   └── validator/            # validação de input
└── test/
    ├── api/                  # testes de API (httptest)
    ├── integration/          # testes com testcontainers
    └── fixtures/             # dados de teste reutilizáveis
```

---

## Padrões obrigatórios

### Handlers

```go
// Sempre usar este padrão — sem lógica de negócio no handler
func (h *MatchHandler) GetLive(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    matches, err := h.service.GetLiveMatches(ctx)
    if err != nil {
        h.respondError(w, err)
        return
    }

    h.respond(w, http.StatusOK, matches)
}
```

### Queries pgx — SEMPRE parametrizadas

```go
// CORRETO — parâmetro posicional pgx
row := db.QueryRow(ctx,
    "SELECT id, name FROM teams WHERE id = $1",
    teamID,
)

// NUNCA fazer isto — SQL injection
query := fmt.Sprintf("SELECT * FROM teams WHERE id = '%s'", teamID) // ❌
```

### Erros de domínio tipados

```go
// Em internal/domain/errors.go
var (
    ErrNotFound      = errors.New("not found")
    ErrUnauthorized  = errors.New("unauthorized")
    ErrRateLimited   = errors.New("rate limited")
    ErrInvalidInput  = errors.New("invalid input")
)

// Handler mapeia para status HTTP
func (h *BaseHandler) respondError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        h.respond(w, http.StatusNotFound, errorBody(err))
    case errors.Is(err, domain.ErrUnauthorized):
        h.respond(w, http.StatusUnauthorized, errorBody(err))
    case errors.Is(err, domain.ErrRateLimited):
        h.respond(w, http.StatusTooManyRequests, errorBody(err))
    default:
        h.respond(w, http.StatusInternalServerError, errorBody(err))
    }
}
```

### Workers — idempotência obrigatória

```go
// Todo worker deve ser idempotente — processar a mesma mensagem
// duas vezes não deve produzir estado incorreto
func (w *StandingsWorker) Process(ctx context.Context, msg amqp091.Delivery) error {
    var event domain.MatchEvent
    if err := json.Unmarshal(msg.Body, &event); err != nil {
        // Mensagem malformada — dead letter, não retry
        msg.Nack(false, false)
        return fmt.Errorf("unmarshal event: %w", err)
    }

    if err := w.service.RecalculateStandings(ctx, event); err != nil {
        // Erro de negócio — retry com backoff
        msg.Nack(false, true)
        return fmt.Errorf("recalculate standings: %w", err)
    }

    msg.Ack(false)
    return nil
}
```

### Security headers — middleware obrigatório em todas as rotas

```go
func SecurityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        w.Header().Set("Content-Security-Policy",
            "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
        next.ServeHTTP(w, r)
    })
}
```

### Rate limiting — por IP e por usuário autenticado

```go
// Limites padrão (ajustar por endpoint)
// Anônimo:       60 req/min por IP
// Autenticado:   300 req/min por user_id
// WebSocket:     10 conexões simultâneas por IP
// Webhook afiliado: 100 req/min por parceiro (IP fixo da casa)
```

---

## Regras de negócio críticas

### Standings worker

1. Recebe `match_event` do tipo `full_time`
2. Lê `points_config` e `standings_rule` do `competition_stages` da partida
3. Recalcula W/L/OTW/OTL/PTS/GF/GA/GD para os dois times
4. Aplica tiebreakers na ordem definida em `standings_rule.tiebreaker_order`
5. Atualiza `rank_overall` e `rank_in_group` para TODOS os times do stage (não só os dois da partida)
6. Avalia `clinched` via magic number quando aplicável
7. Determina `zone_id` com base em `standing_zones` do stage
8. Para médias argentinas: calcula `historical_average` buscando `standings` das temporadas `season-1`, `season-2`, `season-3`
9. Publica update via Redis pub/sub para broadcast WebSocket
10. **Nunca** recalcula na query — sempre persiste em `standings`

### NHL bracket worker

Quando `competition_stage.status` muda para `completed` (fim da regular season):
1. Lê os dois líderes de divisão de cada conferência com seus records
2. Identifica WC1 e WC2 (2 melhores records dentre não-líderes por conferência)
3. Aloca: div winner com pior record recebe WC1, o outro recebe WC2
4. Grava `bracket_partition` em `standings` para cada time de playoff
5. Cria registros em `playoff_series` para Wild Card Round:
   - `(div_winner_A, wc_allocated_A)` e `(2nd_div_A, 3rd_div_A)` para divisão A
   - `(div_winner_M, wc_allocated_M)` e `(2nd_div_M, 3rd_div_M)` para divisão M
6. Para Conf Final e Stanley Cup: `home_advantage_method = by_regular_season_record`
   — comparar `home_ice_record.pts` dos dois times

### Fantasy scoring worker

1. Recebe `match_event` de qualquer tipo (goal, homerun, ip_pitched, etc.)
2. Busca todas as `fantasy_leagues` do esporte da partida com `status = active`
3. Para cada liga: lê `scoring_rules jsonb`
4. Para cada liga: busca todos os `fantasy_rosters` onde `athlete_id = event.athlete_id`
5. Calcula pontos do evento: `pts = scoring_rules[event.type] * multiplier`
6. Upsert em `fantasy_scores`: incrementa `points`, atualiza `breakdown jsonb`
7. Publica update de placar do confronto semanal via Redis pub/sub
8. **Idempotência**: usar `event.id` como chave de deduplicação no Redis antes de processar

---

## Testes — obrigatório por PR

### Estrutura de um teste de handler

```go
func TestMatchHandler_GetLive(t *testing.T) {
    t.Run("returns live matches", func(t *testing.T) {
        // arrange
        svc := &mockMatchService{matches: fixtures.LiveMatches()}
        h := handler.NewMatchHandler(svc)
        req := httptest.NewRequest(http.MethodGet, "/matches?status=live", nil)
        w := httptest.NewRecorder()

        // act
        h.GetLive(w, req)

        // assert
        assert.Equal(t, http.StatusOK, w.Code)
        var body []domain.Match
        json.Unmarshal(w.Body.Bytes(), &body)
        assert.Len(t, body, len(fixtures.LiveMatches()))
    })

    t.Run("returns 401 without auth token", func(t *testing.T) {
        // ... testar middleware de auth
    })

    t.Run("returns 429 after rate limit exceeded", func(t *testing.T) {
        // ... testar rate limiting
    })

    t.Run("security headers are present", func(t *testing.T) {
        // ...
        assert.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
        assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
        assert.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
    })
}
```

### Testes de integração com testcontainers

```go
//go:build integration

func TestStandingsRepository_Upsert(t *testing.T) {
    ctx := context.Background()

    // Sobe Postgres real em Docker
    pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: testcontainers.ContainerRequest{
            Image:        "postgres:16",
            ExposedPorts: []string{"5432/tcp"},
            Env: map[string]string{
                "POSTGRES_DB":       "scout_test",
                "POSTGRES_USER":     "scout",
                "POSTGRES_PASSWORD": "scout",
            },
            WaitingFor: wait.ForListeningPort("5432/tcp"),
        },
        Started: true,
    })
    require.NoError(t, err)
    defer pgContainer.Terminate(ctx)

    // Rodar migrations
    // Testar upsert real
}
```

### Checklist de segurança obrigatório por PR

- [ ] Todas as queries pgx usam parâmetros posicionais ($1, $2…)
- [ ] Nenhum dado de usuário concatenado em string SQL
- [ ] Rotas autenticadas testadas sem token (deve retornar 401)
- [ ] Rotas autenticadas testadas com token expirado (deve retornar 401)
- [ ] Rate limiting testado para o endpoint novo
- [ ] Security headers presentes no teste do handler
- [ ] Dados de um usuário não acessíveis por outro (testar isolamento)
- [ ] Webhook de parceiro valida assinatura HMAC antes de processar
- [ ] `gosec` sem issues novas

---

## Migrations

```bash
# Criar nova migration
goose -dir db/migrations create nome_descritivo sql

# Aplicar
goose -dir db/migrations postgres "$DATABASE_URL" up

# Rollback
goose -dir db/migrations postgres "$DATABASE_URL" down

# Status
goose -dir db/migrations postgres "$DATABASE_URL" status
```

Nomenclatura: `YYYYMMDDHHMMSS_descricao_em_ingles.sql`
Exemplo: `20250605120000_create_sports_and_teams.sql`

Toda migration deve ter `-- +goose Up` e `-- +goose Down` completos.
Nunca fazer DROP sem confirmar que o Down é reversível.

---

## Comandos úteis

```bash
# Rodar API em modo desenvolvimento
cd apps/api && go run cmd/server/main.go

# Rodar todos os workers
cd apps/workers && go run cmd/workers/main.go

# Testes unitários com verbose
go test -v ./...

# Testes com race detector (obrigatório para workers e WebSocket)
go test -race ./...

# Coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Lint
golangci-lint run ./...

# Security scan
gosec ./...

# Verificar se binário compila sem erros
go build ./...
```

---

## Worker apifootball — referência de uso

O worker `apps/workers/cmd/apifootball/` importa dados históricos do api-football.com
e agrega standings e estatísticas de atletas. Sempre rodar a partir de `apps/workers/`.

### Fluxo completo recomendado para uma liga/temporada nova

```bash
cd apps/workers
source ../../.env   # ou: set -a && source ../../.env && set +a

# 1. Importar partidas (resultados + stats de equipe)
go run ./cmd/apifootball/ --mode=historical --leagues=71 --from=2010 --to=2012 --rate=30

# 2. Importar eventos por partida (gols, cartões — necessário para artilheiros)
go run ./cmd/apifootball/ --mode=events    --leagues=71 --from=2010 --to=2012 --rate=30

# 3. Agregar standings (guarda: só roda se todos os eventos foram importados)
go run ./cmd/apifootball/ --mode=standings --leagues=71 --from=2010 --to=2012 --rate=30

# 3b. Forçar standings sem eventos (posições corretas, sem artilheiros)
go run ./cmd/apifootball/ --mode=standings --leagues=71 --from=2013 --to=2018 --rate=30 --force

# 4. Recomputar athlete_season_stats do zero (sem chamadas à API)
go run ./cmd/apifootball/ --mode=rebuild-stats
```

### Flags

| Flag | Padrão | Descrição |
|------|--------|-----------|
| `--mode` | `historical` | `historical \| events \| standings \| rebuild-stats \| estimate` |
| `--leagues` | `71` | IDs api-football separados por vírgula. 71=Série A, 73=Copa do Brasil |
| `--from` | `2012` | Primeira temporada do range |
| `--to` | ano atual | Última temporada (inclusive) |
| `--season` | — | Temporada única (sobrescreve `--from`/`--to`) |
| `--rate` | `30` | Requisições por minuto (30 para plano Pro, 10 para Free) |
| `--skip-stats` | `false` | Pula chamadas de stats por partida (economiza quota) |
| `--force` | `false` | `--mode=standings`: ignora a guarda de eventos importados |

### Estimativa de quota antes de importar

```bash
go run ./cmd/apifootball/ --mode=estimate --leagues=71 --from=2010 --to=2018
```

### Variáveis de ambiente obrigatórias

```
API_FOOTBALL_KEY   # chave do api-football.com
DATABASE_URL       # PostgreSQL connection string
```

### Ligas implementadas

| ID | Liga | Slug |
|----|------|------|
| 71 | Brasileirão Série A | `brasileirao-serie-a` |
| 73 | Copa do Brasil | `copa-do-brasil` |

Para ligas não mapeadas: usa ID como slug (`league-{id}`), sem zones de classificação.
