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
