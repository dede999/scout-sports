# CLAUDE.md — Scout

## O que é o Scout

Scout é uma plataforma B2C de dados esportivos ao vivo com Fantasy Engine integrado.
Público-alvo: fã de esportes brasileiro (e futuros mercados anglófonos) que quer
placar ao vivo, histórico profundo de estatísticas e fantasy sports num só lugar.

Produto comercial. Fontes de receita:
1. Anúncios display (Google AdSense → Setupad quando atingir 10k sessões/mês)
2. Afiliação com casas de apostas (CPA e RevShare — Betano, Bet365, Superbet)
3. Odds ao vivo integradas na tela de partida (link rastreado por parceiro)
4. Assinatura Scout Pro (stats avançados, fantasy ilimitado, sem ads, cashback no parceiro)

---

## Stack

| Camada            | Tecnologia                        | Motivo                                                  |
|-------------------|-----------------------------------|---------------------------------------------------------|
| Backend API       | Go + Chi                          | Goroutines para WebSocket + workers. Binário único.     |
| Workers de fila   | Go + RabbitMQ (amqp091-go)        | standings worker, fantasy_scores worker, odds worker    |
| Banco de dados    | PostgreSQL + pgx v5               | Schema relacional complexo. pgx é o melhor driver.      |
| Cache + pub/sub   | Redis (go-redis v9)               | Standings, odds, sessões, broadcast de eventos          |
| Frontend scores   | Next.js 15 + Tailwind + Shadcn/ui | scores.scout.app — SSR para SEO + client para live      |
| Frontend fantasy  | Next.js 15 + Zustand              | fantasy.scout.app — draft ao vivo via WebSocket         |
| Monorepo          | Turborepo                         | packages/ui, packages/shared, apps/*                    |
| Infra             | Hetzner CX22 → CCX23              | €4/mês MVP. Docker Compose. Migra para dedicado.        |
| CI/CD             | GitHub Actions                    | Build, test, deploy por subdomínio                      |

### Estrutura do monorepo

```
scout/
├── apps/
│   ├── api/              # Go — HTTP + WebSocket
│   ├── workers/          # Go — RabbitMQ consumers
│   ├── scores/           # Next.js — scores.scout.app
│   └── fantasy/          # Next.js — fantasy.scout.app
├── packages/
│   ├── ui/               # Design system compartilhado (Shadcn base)
│   ├── shared/           # Tipos TypeScript compartilhados
│   └── config/           # ESLint, Tailwind, tsconfig base
├── db/
│   ├── migrations/       # SQL migrations (goose)
│   └── seeds/            # Seed data por liga
├── docker-compose.yml
├── docker-compose.prod.yml
└── CLAUDE.md
```

---

## Regras de código

- Todo código, variáveis, colunas SQL, comentários e commits em **inglês**
- Strings de UI voltadas ao usuário em **português (BR)**
- Go: seguir `gofmt` + `golangci-lint`. Sem magic strings — usar constantes tipadas.
- TypeScript: strict mode sempre. Sem `any` explícito.
- SQL: snake_case para tudo. Migrations versionadas com goose (`YYYYMMDDHHMMSS_description.sql`)
- Commits: conventional commits (`feat:`, `fix:`, `chore:`, `docs:`)

---

## Testes

### O que testar

Testar **lógica de negócio pura**. Não testar wrappers triviais de DB, getters simples ou componentes React SSR.

| Camada | Testar | Não testar |
|--------|--------|------------|
| Go store | — | queries diretas (coberto por integration) |
| Go domain/logic | standings tiebreakers, fantasy scoring, bracket seeding, `isCleanBracket` | structs sem comportamento |
| Go handlers | respostas HTTP via `httptest` (integration) | handlers que só chamam store |
| TypeScript | funções puras exportadas (`groupByGroupName`, `primaryLeagueSlug`, `isCleanBracket`, `aggregate`) | componentes React, páginas SSR |

### Go — testes unitários

Arquivo `_test.go` ao lado do arquivo testado. Usar table-driven tests com `t.Run`:

```go
func TestStandingsTiebreaker(t *testing.T) {
    cases := []struct {
        name string
        in   []Standing
        want []Standing
    }{
        {"head_to_head wins", ...},
        {"goal_diff fallback", ...},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) { ... })
    }
}
```

Fixtures estáticas em `testdata/*.json` — nunca inline JSON longo no teste.

### Go — testes de integração (API)

Usar `httptest.NewRecorder()` + router real, mas com store substituído por implementação em memória ou banco de testes.

```go
// apps/api/internal/handler/teams_test.go
func TestTeamHandler_Get(t *testing.T) {
    store := &fakeTeamStore{...}
    h := NewTeamHandler(store)
    rec := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/abc123", nil)
    h.Routes().ServeHTTP(rec, req)
    assert.Equal(t, 200, rec.Code)
}
```

Banco real: usar **testcontainers-go** (módulo `postgres`). Um container PostgreSQL é iniciado uma vez em `TestMain`, todas as migrations são aplicadas, e o `*pgxpool.Pool` é compartilhado entre os testes. Isolamento via `cleanupTables(t, "tabela1", "tabela2")` — registra `t.Cleanup` com `DELETE` em ordem inversa de FK. Sem rollback de transação e sem interface wrapper: stores usam `*pgxpool.Pool` concreto diretamente.

### TypeScript — testes unitários

Usar **Vitest** (já compatível com Turborepo). Arquivos `*.test.ts` ao lado do código.

```
packages/shared/src/utils/standings.test.ts
apps/scores/lib/bracket.test.ts
```

Testar apenas funções exportadas puras — sem `jsdom`, sem `render()`:

```typescript
import { describe, it, expect } from "vitest";
import { isCleanBracket } from "./bracket";

describe("isCleanBracket", () => {
  it("accepts 8→4→2→1", () => {
    expect(isCleanBracket(mockRounds([8, 4, 2, 1]))).toBe(true);
  });
  it("rejects 4→2→1→1 (flat last hop)", () => {
    expect(isCleanBracket(mockRounds([4, 2, 1, 1]))).toBe(false);
  });
});
```

### Rodar testes

```bash
# Go — todos
go test ./...

# Go — verbose com race detector
go test -race -v ./...

# TypeScript — todos
pnpm test

# TypeScript — watch
pnpm test --watch
```

---

## Commits atômicos

**Um commit = uma mudança coesa e que passa em todos os checks.**

### Workflow para tarefas multi-step

Antes de implementar qualquer tarefa que envolva mais de um arquivo ou mais de um domínio:

1. **Mapear** as dependências — o que precisa existir antes de cada parte
2. **Propor** a sequência de commits ao usuário antes de começar (ex.: "farei 3 commits: migration → store → handler")
3. **Executar um commit por vez**: rodar o checklist completo, confirmar que passa, commitar — só então avançar
4. **Nunca avançar** para o próximo commit se o anterior não compilar ou falhar nos testes

Sequência típica para uma feature com banco:
```
commit 1 — db:      migration SQL (nova tabela ou coluna)
commit 2 — store:   query + método no store
commit 3 — domain:  tipo Go atualizado (se necessário)
commit 4 — api:     handler HTTP + rota
commit 5 — shared:  tipo TypeScript atualizado (se necessário)
commit 6 — scores:  componente ou página frontend
```

Cada commit deve ser deployável com os anteriores: migration aplicada → store compila e testa → handler responde → frontend renderiza.

### Checklist antes de cada commit

```bash
# Go
go build ./...          # deve compilar sem erros
go vet ./...            # sem warnings
go test ./...           # todos os testes passam

# TypeScript
npx tsc --noEmit        # sem erros de tipo
pnpm test               # todos os testes passam
```

### Regras de atomicidade

- Cada commit é **deployável independentemente** — não deixa o sistema em estado quebrado
- Uma migration SQL = um commit separado dos handlers que a usam (ordem: migration → código)
- Refactor e feature nunca no mesmo commit
- Correção de dados (SQL direto) = commit separado, prefixo `fix(data):`
- Alterações de schema de tipo compartilhado (`packages/shared/types`) = commit que também inclui todos os consumidores que precisam atualizar

### Formato dos commits

```
<tipo>(<escopo>): <descrição imperativa em inglês>

feat(standings): add wc_rank to group-stage third-place teams
fix(team-page): derive sport name from DB instead of hardcoding
fix(data): reassign Copa do Mundo Group Stage standings to correct groups
chore(api): bump pgx to v5.7
test(bracket): add isCleanBracket edge cases
```

Escopos comuns: `api`, `workers`, `scores`, `fantasy`, `standings`, `bracket`, `fantasy-engine`, `auth`, `data`, `db`, `infra`.

---

## Arquitetura de eventos (padrão central)

Todo dado ao vivo segue este fluxo. Nunca calcular standings ou fantasy scores on-the-fly em query.

```
API externa (SportRadar / api-football)
    └─► Ingestor Go (polling ou webhook)
            └─► RabbitMQ exchange: sports.events
                    ├─► standings.worker     → upsert standings + zone_id + clinched
                    ├─► fantasy.worker       → upsert fantasy_scores por league
                    ├─► odds.worker          → atualiza cache Redis de odds ao vivo
                    └─► ws.broadcaster       → Redis pub/sub → WebSocket clients
```

**Regra:** nenhum handler HTTP calcula classificação ou pontuação fantasy.
Esses valores são sempre lidos de `standings` e `fantasy_scores` (pré-calculados).

---

## Schema do banco — domínios

### Domínio 1 — Sports Core

| Tabela         | Descrição                                                        |
|----------------|------------------------------------------------------------------|
| `sports`       | Catálogo de esportes. `config jsonb` define posições e períodos. |
| `teams`        | Times de todos os esportes. `colors jsonb`, `crest_url`, `external_ids jsonb`. |
| `athletes`     | Atletas. `position` por esporte. `external_ids jsonb` mapeia APIs. |
| `matches`      | Partidas. `score jsonb`, `clock jsonb`, `stats jsonb` — flexíveis por esporte. `series_id` para playoff. |
| `match_events` | Gols, cartões, subs, innings, home runs. `team_id` obrigatório — atribuição de evento por time. `payload jsonb`. |

### Domínio 2 — Competition Structure

| Tabela                    | Descrição                                                                          |
|---------------------------|------------------------------------------------------------------------------------|
| `competitions`            | Competição raiz. `tier`, `country_code`, `parent_competition_id`, `structure_config jsonb`. |
| `competition_stages`      | Cada fase. `stage_type` (league/knockout/play_in/qualifying/…). `points_config`, `standings_rule`, `bye_week_seeds[]`. |
| `stage_transitions`       | Grafo de avanço entre stages. `selector_type`, `selector_config`, `bracket_zone`, `wc_priority`, `slot_type`, `outcome_label`. |
| `slot_inheritance_rules`  | Herança de vaga quando ocupante natural já está classificado. `inheritance_method`: `next_in_source` (BR/Libertadores) ou `coefficient_based` (UEFA — fase 2). |
| `bracket_configs`         | Tipo de bracket por stage knockout. `bracket_type`: `seed_global`, `divisional_parallel` (NHL), `fixed`, `re_seed`. `home_advantage_method`, `wc_allocation_rule`, `series_config`. |
| `standings`               | Calculada por worker. `rank_overall`, `rank_in_group`, `seed`, `clinched`, `zone_id`, `wc_rank`, `bracket_partition`, `home_ice_record jsonb`, `historical_average` (médias argentinas), `extra_stats jsonb`. |
| `standing_zones`          | Zonas visuais da tabela. `rank_from/to`, `scope`, `color`, `transition_id`. |
| `competition_entries`     | Participação de time em competição. `credential` (1st, 2nd, title_holder, el_winner…), `path` (champions/league), `parent_entry_id` para jornada multi-competição (UCL → UEL), `stages_completed uuid[]`, `entry_stage_id`. |
| `playoff_series`          | Série de playoff. `wins_home/away`, `games_to_win`, `bracket_partition`, `bracket_partition_type` (divisional/conference/league). |

**Nota NHL — bracket divisional_parallel:**
Wild Card Round: Div Winner vs WC alocado + 2º vs 3º (dentro de cada divisão).
WC1 (melhor record) → divisão cujo winner tem pior record. WC2 → outra divisão.
Divisional Round: vencedor (DW vs WC) vs vencedor (2º vs 3º) — ainda dentro da divisão.
Conference Final: quadrangular Div A vs quadrangular Div M.
Home ice em Conf Final e Stanley Cup: `home_advantage_method: by_regular_season_record`.

**Nota médias argentinas:**
`standings_rule.tiebreaker_order` suporta `historical_average`.
`standings_rule.historical_average_config`: `{seasons: 3, weight_by_matches_played: true, purpose: "relegation_only"}`.
Não afeta campeão nem vagas de Libertadores — só determina rebaixamento.

### Domínio 3 — History Vault

| Tabela               | Descrição                                                                       |
|----------------------|---------------------------------------------------------------------------------|
| `team_season_stats`  | Stats por time por temporada. `basic_stats`, `power_play`, `shooting`, `advanced`, `situational` — todos jsonb. `finish` (string display "4th of 8 Atlantic"), `furthest_stage_id`, `exit_series_id`. |
| `sport_stat_schemas` | Contrato dos jsonb de stats por esporte. Frontend lê isso para saber quais campos renderizar sem if/else no código. |
| `preseason_odds`     | Odds pré-temporada por time. `market` (stanley_cup, championship, relegation, ou_wins), `odds_open`, `odds_current`, `ou_line`, `aff_link`. Gancho direto para afiliação. |

### Domínio 4 — Fantasy Engine

| Tabela             | Descrição                                                                        |
|--------------------|----------------------------------------------------------------------------------|
| `fantasy_leagues`  | Liga. `format` (h2h_weekly/roto/total_pts/dynasty), `draft_type`, `schedule jsonb` (regular_weeks, playoff_weeks), `scoring_rules jsonb`, `roster_slots jsonb`, `waiver_type`, `keeper_count`. |
| `fantasy_teams`    | Time do manager. `colors jsonb` {primary, secondary} — renderizado nos crests da UI. `faab_budget`, `season`. |
| `fantasy_rosters`  | Atletas no elenco. `slot` (SP/OF/BN/IL), `acquired_via`, `keeper_round`.        |
| `fantasy_scores`   | **Calculada por worker.** `points numeric(8,2)`, `breakdown jsonb` (auditável evento a evento), `week`. Nunca calculada on-the-fly. |

**Calendário por esporte:**
- NFL: 17 semanas regulares + 2-3 playoffs
- MLB: 26 semanas regulares + 3 playoffs
- NHL: 24 semanas regulares + 2-3 playoffs
- Futebol BR: 38 rodadas (por rodada ou semanal — configurável)

### Domínio 5 — Users & Auth

| Tabela  | Descrição                                                                              |
|---------|----------------------------------------------------------------------------------------|
| `users` | `subscription_tier: free | pro`, `ads_enabled bool` (calculado do tier), `country_code` para localização de odds e língua. |

### Domínio 6 — Affiliate & Revenue

| Tabela              | Descrição                                                                         |
|---------------------|-----------------------------------------------------------------------------------|
| `affiliate_clicks`  | Cada clique em odd ou link de parceiro. `match_id` de contexto, `partner`, `market`, `aff_tag`, `converted bool`, `commission numeric(10,2)` (atualizado via webhook da casa). |

---

## Monetização — regras de implementação

### Anúncios display
- Usuários `subscription_tier: free` → Google AdSense via script no layout
- Usuários `subscription_tier: pro` → `ads_enabled: false`, sem injeção de script
- Posicionamento: entre cards de partidas na lista, nunca na tela expandida de partida ao vivo
- Meta: migrar para Setupad/Ezoic quando atingir 10k sessões/mês (CPM 3-5x maior)

### Odds ao vivo (afiliação contextual)
- Exibidas na tela expandida de partida, ao lado das stats
- São dados úteis, não ads intrusivos — ficam visíveis para usuários Pro também
- Todo clique registra em `affiliate_clicks` com `match_id` de contexto
- Link gerado com `aff_tag` único por usuário + partida para rastreamento
- Webhook do parceiro atualiza `converted` e `commission` via endpoint dedicado

### Scout Pro
- Remove ads display
- Stats avançados desbloqueados (xG histórico, advanced analytics)
- Fantasy: ligas ilimitadas (free = 1 liga)
- Cashback no parceiro de apostas (negociado como parte do deal de afiliação)
- Cobrança: R$15-25/mês (testar price point após MVP)

---

## Esportes — escopo MVP e roadmap

### MVP (futebol BR como base de validação)
- Brasileirão Série A e B
- Copa do Brasil
- Libertadores (fase de grupos + knockout)
- Sul-Americana
- Recopa Sul-Americana

### Fase 2 (expansão principal)
- NHL completo (bracket divisional_parallel implementado)
- MLB completo (wild card series + division series + LCS + WS)
- NFL completo (bye weeks + seeds)
- Premier League, La Liga, Serie A, Bundesliga, Ligue 1
- UEFA Champions League (novo formato 2024+)
- UEFA Europa League + Conference League

### Fase 3
- Ligas latino-americanas (Argentina com médias, México Apertura/Clausura)
- NBA (play-in implementado)
- Coeficiente UEFA para herança de vagas
- Coaches por temporada (`team_coaching_stints`)
- AHL bracket assimétrico

### Adiado indefinidamente
- KHL
- Ranji Trophy
- Ligas com número variável de times por temporada

---

## Design — fonte da verdade

**`docs/skills/design/SKILL.md`** é a fonte de verdade completa de design: identidade, paleta, tipografia, componentes, animações, padrões de layout e guia de preenchimento de espaço.

Princípios que toda implementação de UI deve seguir:
- **Espaço vazio = desperdício de contexto.** Sempre perguntar: "o que o usuário quer saber a seguir?" e colocar isso no espaço disponível. Ver seção "Preenchimento de espaço por página" no SKILL.md.
- **Skeleton loader, nunca spinner.** Todo estado de loading mostra a forma do conteúdo que vai chegar.
- **Ambient Identity.** Páginas de time usam a cor primária do time como gradient radial sutil no hero.
- **Data Hero Stats.** Métricas-chave são exibidas com número grande (38px), label pequena (10px), contexto abaixo.
- **Nenhum hex hardcoded.** Sempre via tokens CSS ou `teams.colors` do banco.

---

## Telas principais — referências de design

### scores.scout.app
1. **Home / Live Feed** — cards colapsados por padrão. Expande inline. MLB: box score por inning + diamond de bases + count.
2. **Tela de partida** — tabs: Stats | Timeline | Escalação | H2H. Odds ao vivo do parceiro na lateral. Timeline com eventos atribuídos por time (esquerda = casa, direita = visitante).
3. **Página de time** — histórico estilo Hockey Reference: N temporadas, finish, playoff result (linkável para série), treinador (fase 3), stats avançados.
4. **Classificação** — tabela com zonas coloridas (verde playoff, amarelo wild card, vermelho rebaixamento). NHL: separado por divisão/conferência com seeds. Brasileirão: flat com 4 zonas (Libertadores grupos, Libertadores pré, Sul-Americana, Rebaixamento).

### fantasy.scout.app
1. **Sala de draft ao vivo** — WebSocket, timer regressivo verde→amarelo→vermelho, lista de jogadores com crest do time real, meu roster com crest do fantasy team nas cores escolhidas pelo manager.
2. **Confronto semanal** — placar ao vivo entre dois managers, jogadores ativos vs já jogaram.
3. **Classificação da liga** — W-L record, seed para playoffs, indicador de clinch.
4. **Gerenciamento de roster** — slots por posição, waiver wire, trades.

### Design system (paleta Scout)
```
Carbon:   #0E1117  (background primário)
Ink:      #141B22  (cards)
Slate:    #1C2730  (inputs, hover)
Signal:   #00C896  (ao vivo, confirmações, playoffs)
Live:     #00E8B0  (pulsante — dot ao vivo)
Alert:    #FF4D4D  (cartão vermelho, rebaixamento, erro)
Gold:     #FACC15  (fantasy, odds, wild card, campeão)
Frost:    #E8EAF0  (texto primário em dark mode)
Blue:     #378ADD  (time visitante nas stat bars)
Purple:   #C084FC  (afiliação, receita)
Orange:   #FF8A4C  (histórico, séries)
```

---

## APIs de dados esportivos

### MVP (gratuito / baixo custo)
- **api-football** (plano gratuito) — futebol BR e principais ligas europeias
- **The Sports DB** — histórico, escudos, dados básicos
- **ESPN API não-oficial** — dados adicionais com rate limiting

### Fase 2 (pago)
- **SportRadar** — NHL, MLB, NFL com dados ao vivo profissionais
- **Opta / Stats Perform** — stats avançados (xG, passes progressivos)

### Modelo de ingestão
- Polling a cada 30s para partidas ao vivo
- Webhook quando disponível (SportRadar suporta)
- Fallback: polling a cada 5min para partidas do dia seguinte

---

## O que NÃO fazer

- Nunca calcular `standings` ou `fantasy_scores` em query on-the-fly
- Nunca expor `aff_tag` de outro usuário via API
- Nunca misturar fantasy com prize pool real sem consultar advogado (DFS tem regulação específica no BR)
- Nunca reproduzir logos de times sem licença — usar `crest_url` de CDN próprio com imagens licenciadas ou geradas
- Nunca fazer polling de API externa dentro de um handler HTTP — sempre via worker assíncrono
- Nunca mostrar ads para usuários `subscription_tier: pro`

---

## Adiado para depois do MVP

- `team_coaching_stints` — treinador por temporada com record
- `association_coefficients` — coeficiente UEFA por país por temporada
- `slot_inheritance_rules.inheritance_method: coefficient_based` — herança UEFA
- Apertura/Clausura (Argentina, México) — `competition_group`
- AHL bracket assimétrico
- Fantasy com prize pool (exige licença DFS)
- App mobile nativa (React Native — depois que a web estiver validada)
