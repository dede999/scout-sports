package live

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 45 * time.Second
)

// Msg is broadcast to every subscriber of a match.
type Msg struct {
	Type    string          `json:"type"`
	MatchID string          `json:"match_id"`
	Status  string          `json:"status"`
	Score   json.RawMessage `json:"score,omitempty"`
	Clock   json.RawMessage `json:"clock,omitempty"`
}

// Hub manages WebSocket connections grouped by match ID.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[*client]struct{})}
}

func (h *Hub) subscribe(matchID string, c *client) {
	h.mu.Lock()
	if h.rooms[matchID] == nil {
		h.rooms[matchID] = make(map[*client]struct{})
	}
	h.rooms[matchID][c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) unsubscribe(matchID string, c *client) {
	h.mu.Lock()
	delete(h.rooms[matchID], c)
	if len(h.rooms[matchID]) == 0 {
		delete(h.rooms, matchID)
	}
	h.mu.Unlock()
}

// Broadcast sends msg to all clients subscribed to matchID.
// Drop policy: if a client's buffer is full it is skipped (it will reconnect).
func (h *Hub) Broadcast(matchID string, msg Msg) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.RLock()
	clients := make([]*client, 0, len(h.rooms[matchID]))
	for c := range h.rooms[matchID] {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		select {
		case c.send <- data:
		default:
		}
	}
}

// Subscribers returns the number of clients watching matchID.
func (h *Hub) Subscribers(matchID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[matchID])
}

// ─── client ───────────────────────────────────────────────────────────────────

var upgrader = websocket.Upgrader{
	ReadBufferSize:  512,
	WriteBufferSize: 4096,
	// CheckOrigin is permissive here; the CORS middleware handles HTTP requests.
	// In production, restrict to known origins.
	CheckOrigin: func(r *http.Request) bool { return true },
}

type client struct {
	send chan []byte
}

// Serve upgrades the connection, subscribes to the hub, and blocks until close.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, matchID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Warn("ws upgrade failed", "err", err, "match_id", matchID)
		return
	}

	c := &client{send: make(chan []byte, 16)}
	h.subscribe(matchID, c)
	slog.Info("ws client connected", "match_id", matchID)

	defer func() {
		h.unsubscribe(matchID, c)
		_ = conn.Close()
		slog.Info("ws client disconnected", "match_id", matchID)
	}()

	go writePump(conn, c)
	readPump(conn) // blocks until connection closes
}

func readPump(conn *websocket.Conn) {
	conn.SetReadLimit(256)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func writePump(conn *websocket.Conn, c *client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
