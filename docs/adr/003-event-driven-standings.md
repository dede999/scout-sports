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
