# Scout

Plataforma B2C de dados esportivos ao vivo com Fantasy Engine integrado.

Live scores · Histórico profundo · Fantasy sports · Odds integradas

---

## Visão do produto

O Scout resolve três problemas num só lugar:

1. **Dados ao vivo** — placares, estatísticas e timeline de eventos em tempo real para múltiplos esportes, com profundidade que nenhum concorrente entrega em português
2. **Histórico** — o "Sports Reference BR" que nunca foi construído: H2H, stats por temporada, jornada de cada time em cada competição
3. **Fantasy sports** — ligas altamente customizáveis integradas aos dados ao vivo, sem precisar abrir outro app

**Monetização:**
- Anúncios display (Google AdSense → Setupad)
- Afiliação com casas de apostas (CPA + RevShare)
- Odds ao vivo integradas na tela de partida
- Scout Pro (R$15–25/mês): sem ads, stats avançados, fantasy ilimitado, cashback no parceiro

---

## Stack

| Camada          | Tecnologia                  |
|-----------------|-----------------------------|
| Backend API     | Go + Chi                    |
| Workers         | Go + RabbitMQ (amqp091-go)  |
| Banco de dados  | PostgreSQL 16 + pgx v5      |
| Cache / pub-sub | Redis 7 + go-redis v9       |
| Frontend scores | Next.js 15 + Tailwind + Shadcn/ui |
| Frontend fantasy| Next.js 15 + Zustand        |
| Monorepo        | Turborepo                   |
| Infra           | Hetzner CX22 + Docker Compose |
| CI/CD           | GitHub Actions              |

---

## Estrutura do monorepo

```
sports_app/
├── apps/
│   ├── api/                  # Go — HTTP REST + WebSocket
│   │   ├── cmd/server/       # main.go
│   │   ├── internal/
│   │   │   ├── handler/      # HTTP handlers por domínio
│   │   │   ├── middleware/   # auth, rate limit, cors, security headers
│   │   │   ├── service/      # regras de negócio
│   │   │   └── repository/   # queries PostgreSQL (pgx)
│   │   ├── pkg/              # pacotes internos reutilizáveis
│   │   └── test/             # testes de integração e API
│   ├── workers/              # Go — consumidores RabbitMQ
│   │   ├── standings/        # recalcula standings a cada match_event
│   │   ├── fantasy/          # recalcula fantasy_scores
│   │   └── odds/             # atualiza cache Redis de odds ao vivo
│   ├── scores/               # Next.js — scores.scout.app
│   │   ├── app/              # App Router
│   │   ├── components/
│   │   └── lib/
│   └── fantasy/              # Next.js — fantasy.scout.app
│       ├── app/
│       ├── components/
│       └── lib/
├── packages/
│   ├── ui/                   # Design system (Shadcn base + tokens Scout)
│   ├── shared/               # Tipos TypeScript compartilhados
│   └── config/               # ESLint, Tailwind, tsconfig base
├── db/
│   ├── migrations/           # SQL migrations (goose)
│   └── seeds/                # Seed data por liga
├── docs/                     # Decisões arquiteturais (ADRs)
├── .github/
│   └── workflows/            # CI/CD pipelines
├── docker-compose.yml        # Desenvolvimento local
├── docker-compose.prod.yml   # Produção
├── turbo.json
├── CLAUDE.md                 # Instruções para AI assistants
├── CHANGELOG.md
└── README.md
```

---

## Rodando localmente

### Pré-requisitos

- Go 1.23+
- Node.js 20+
- Docker + Docker Compose
- [goose](https://github.com/pressly/goose) para migrations

```bash
# Instalar goose
go install github.com/pressly/goose/v3/cmd/goose@latest
```

### Setup inicial

```bash
# 1. Clonar e entrar no diretório
git clone <repo>
cd sports_app

# 2. Subir infraestrutura local (Postgres, Redis, RabbitMQ)
docker-compose up -d

# 3. Rodar migrations
goose -dir db/migrations postgres "$DATABASE_URL" up

# 4. Popular seed data (Brasileirão como liga inicial)
go run db/seeds/main.go

# 5. Instalar dependências Node
npm install

# 6. Rodar tudo em paralelo
turbo dev
```

### Variáveis de ambiente

Copie `.env.example` para `.env` na raiz e em cada `apps/*`:

```bash
cp .env.example .env
cp apps/api/.env.example apps/api/.env
cp apps/scores/.env.example apps/scores/.env
cp apps/fantasy/.env.example apps/fantasy/.env
```

Variáveis obrigatórias para desenvolvimento:

```env
# Banco
DATABASE_URL=postgres://scout:scout@localhost:5432/scout_dev?sslmode=disable

# Cache
REDIS_URL=redis://localhost:6379

# Fila
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Auth
JWT_SECRET=dev-secret-mude-em-producao
JWT_EXPIRY=24h

# APIs externas (MVP — plano gratuito)
API_FOOTBALL_KEY=

# Afiliação (preencher quando tiver deal)
BETANO_AFF_ID=
BET365_AFF_ID=

# Ads
ADSENSE_CLIENT_ID=
```

---

## Rodando os testes

### Backend (Go)

```bash
cd apps/api

# Unitários
go test ./...

# Com coverage
go test -cover ./...

# Integração (requer Docker — sobe containers reais)
go test -tags integration ./test/...

# Security scan
gosec ./...
```

### Frontend (Next.js)

```bash
# Unitários e componentes
npm run test --workspace=apps/scores
npm run test --workspace=apps/fantasy

# E2E (Playwright)
npm run test:e2e --workspace=apps/scores
npm run test:e2e --workspace=apps/fantasy
```

### CI — o que roda em cada PR

1. `go vet` + `golangci-lint`
2. `go test ./...` (unitários)
3. `go test -tags integration ./test/...` (integração com testcontainers)
4. `gosec ./...` (security scan)
5. `vitest run` (frontend unitários)
6. `playwright test` (E2E em headless)
7. Build de produção (falha se quebrar)

**Nenhum PR é mergeado sem todos os checks passando.**

---

## Estratégia de testes

### O que testar em cada camada

| Camada             | Framework                  | O que cobrir                                                  |
|--------------------|----------------------------|---------------------------------------------------------------|
| Handlers HTTP      | `httptest` + `testify`     | Status codes, payload de resposta, headers de segurança       |
| Services           | `testing` + `testify`      | Regras de negócio, edge cases, cálculos de standings/bracket  |
| Repositories       | `testcontainers-go`        | Queries reais contra Postgres — sem mocks de DB               |
| Workers            | `testcontainers-go`        | Processamento de eventos, idempotência, falha e retry         |
| WebSocket          | `gorilla/websocket` test   | Conexão, broadcast, desconexão abrupta                        |
| Componentes React  | `vitest` + Testing Library | Render, interações, estados de loading/error                  |
| Fluxos críticos E2E| Playwright                 | Draft ao vivo, clique em odd, upgrade Pro, login/logout       |

### Casos de segurança obrigatórios por domínio

**API:**
- Rate limiting: testar que IPs são bloqueados após N requests/minuto
- Auth: testar que rotas protegidas retornam 401 sem token válido
- Auth: testar que token expirado retorna 401
- SQL injection: testar inputs maliciosos em todos os parâmetros de query
- CORS: testar que origens não permitidas são rejeitadas

**Afiliação:**
- Testar que `aff_tag` é único por usuário + partida
- Testar que webhook de conversão só aceita requests autenticados do parceiro
- Testar que um usuário não consegue ver clicks/comissões de outro

**Fantasy:**
- Testar que um manager não consegue fazer pick por outro
- Testar que picks fora do timer são rejeitados
- Testar que roster locks são respeitados após lineup lock

**Frontend:**
- Headers: CSP, HSTS, X-Frame-Options, X-Content-Type-Options presentes
- Cookies: JWT em HttpOnly, SameSite=Strict
- Testar que páginas protegidas redirecionam sem token

---

## Decisões arquiteturais (ADRs)

Documentadas em `docs/adr/`. Formato:

```
docs/adr/
├── 001-go-over-rust.md
├── 002-nextjs-over-angular.md
├── 003-event-driven-standings.md
├── 004-jsonb-for-sport-stats.md
└── 005-divisional-parallel-bracket.md
```

Toda decisão significativa que divergir do padrão óbvio deve ter um ADR.

---

## Convenções

- Código, variáveis, SQL, comentários, commits: **inglês**
- Strings de UI para o usuário: **português (BR)**
- Commits: conventional commits (`feat:`, `fix:`, `chore:`, `docs:`, `test:`, `perf:`)
- Branches: `feat/description`, `fix/description`, `chore/description`
- PRs: descrição do problema + solução + como testar + checklist de segurança

---

## Roadmap de esportes

| Fase   | Esportes                                                              |
|--------|-----------------------------------------------------------------------|
| MVP    | Brasileirão A/B, Copa BR, Libertadores, Sul-Americana, Recopa        |
| Fase 2 | NHL, MLB, NFL, Premier League, La Liga, Serie A, UCL, UEL, UECL      |
| Fase 3 | Ligas LatAm, NBA, Bundesliga, Ligue 1, ligas nórdicas                |

Ver `CLAUDE.md` para detalhes completos de schema, arquitetura e regras.
