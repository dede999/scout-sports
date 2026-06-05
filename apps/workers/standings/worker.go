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
