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
