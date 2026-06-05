# Changelog

Todas as mudanças notáveis do Scout são documentadas aqui.

Formato baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/).
Versionamento segue [Semantic Versioning](https://semver.org/lang/pt-BR/).

---

## [Unreleased]

### Planejado
- Scaffolding inicial do monorepo (Turborepo + Docker Compose)
- Migrations iniciais — Domínio 1 (Sports Core) e Domínio 2 (Competition Structure)
- Seed data — Brasileirão Série A 2025
- API handler: `GET /matches` — lista de partidas ao vivo
- API handler: `GET /matches/:id` — detalhes de partida com eventos
- WebSocket: canal de placar ao vivo por partida
- Worker: `standings.worker` — recalcula classificação a cada `match_event`
- Frontend scores: tela de live feed com cards colapsáveis
- Frontend scores: tela expandida de partida (Stats | Timeline | Escalação | H2H)

---

## [0.1.0] — TBD

### Adicionado
- Projeto iniciado
- `CLAUDE.md` — instruções completas para AI assistants
- `README.md` — setup, testes, estrutura e roadmap
- `CHANGELOG.md` — este arquivo
- Skill files para sessões de desenvolvimento backend e frontend
