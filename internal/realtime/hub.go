package realtime

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"json-storage/internal/model"
)

// Hub broadcasts newly persisted requests to connected UI clients. Each client
// subscribes to the active ULID substring filter.
type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
}

type client struct {
	conn       *websocket.Conn
	send       chan []byte
	ulidSearch string
}

type event struct {
	Type    string        `json:"type"`
	Request model.Request `json:"request"`
}

func NewHub() *Hub { return &Hub{clients: make(map[*client]struct{})} }

func (h *Hub) PublishRequest(request model.Request) {
	payload, err := json.Marshal(event{Type: "request.created", Request: request})
	if err != nil {
		log.Printf("websocket: encode request event: %v", err)
		return
	}
	ulid := request.ULID
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.ulidSearch != "" && !strings.Contains(ulid, c.ulidSearch) {
			continue
		}
		select {
		case c.send <- payload:
		default:
			// A slow client must not block request ingestion. Disconnect it so
			// the browser can reconnect and reload the authoritative list.
			go c.conn.Close()
		}
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		// The UI and socket are same-origin; do not allow cross-site sockets.
		return strings.EqualFold(strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://"), r.Host)
	},
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("ulid"))
	if len(search) > 255 {
		http.Error(w, "ulid filter must be at most 255 characters", http.StatusBadRequest)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{conn: conn, send: make(chan []byte, 32), ulidSearch: search}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		_ = conn.Close()
	}()

	done := make(chan struct{})
	conn.SetReadLimit(512)
	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case payload := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-done:
			return
		case <-r.Context().Done():
			return
		}
	}
}
