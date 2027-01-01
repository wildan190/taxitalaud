package realtime

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// Client adalah satu koneksi WebSocket milik seorang pengguna.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	user domain.AuthUser
	send chan []byte

	mu       sync.RWMutex
	tripIDs  map[string]struct{}
	closeOne sync.Once
	done     chan struct{}
}

func newClient(hub *Hub, conn *websocket.Conn, user domain.AuthUser) *Client {
	return &Client{
		hub:     hub,
		conn:    conn,
		user:    user,
		send:    make(chan []byte, clientSendBuffer),
		tripIDs: map[string]struct{}{},
		done:    make(chan struct{}),
	}
}

// enqueue menaruh payload ke antrean kirim. Bila antrean penuh, pesan dibuang
// agar penerbit event tidak ikut terhambat oleh klien yang lambat.
func (c *Client) enqueue(payload []byte) {
	select {
	case <-c.done:
		return
	default:
	}

	select {
	case c.send <- payload:
	default:
		c.hub.log.Warn("antrean kirim klien penuh, pesan dibuang",
			"user_id", c.user.ID, "type", c.user.ActiveRole)
	}
}

func (c *Client) close() {
	c.closeOne.Do(func() { close(c.done) })
	_ = c.conn.Close()
}

func (c *Client) trips() map[string]struct{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	snapshot := make(map[string]struct{}, len(c.tripIDs))
	for tripID := range c.tripIDs {
		snapshot[tripID] = struct{}{}
	}
	return snapshot
}

func (c *Client) addTrip(tripID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tripIDs[tripID] = struct{}{}
}

func (c *Client) removeTrip(tripID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.tripIDs, tripID)
}

// inbound adalah pesan yang dikirim klien.
type inbound struct {
	Action string `json:"action"`
	TripID string `json:"trip_id"`
}

// readPump membaca pesan klien dan menangani langganan trip.
func (c *Client) readPump() {
	defer func() {
		c.hub.remove(c)
		c.close()
	}()

	c.conn.SetReadLimit(maxMessageBytes)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var msg inbound
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}
		switch msg.Action {
		case "subscribe":
			c.hub.subscribe(c, msg.TripID)
		case "unsubscribe":
			c.hub.unsubscribe(c, msg.TripID)
		case "ping":
			c.enqueue([]byte(`{"type":"pong"}`))
		}
	}
}

// writePump mengirim pesan dari antrean dan ping berkala.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case <-c.done:
			return
		case payload := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Handler melayani endpoint WebSocket.
type Handler struct {
	hub      *Hub
	log      *slog.Logger
	upgrader websocket.Upgrader
}

// NewHandler membuat handler WebSocket beserta aturan asal koneksi.
func NewHandler(hub *Hub, allowedOrigins []string, log *slog.Logger) *Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	allowAll := len(allowedOrigins) == 0
	for _, origin := range allowedOrigins {
		if origin == "*" {
			allowAll = true
		}
		allowed[origin] = struct{}{}
	}

	return &Handler{
		hub: hub,
		log: log,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				// Klien native (Android) tidak mengirim Origin.
				if origin == "" || allowAll {
					return true
				}
				_, ok := allowed[origin]
				return ok
			},
		},
	}
}

// Mount mendaftarkan rute WebSocket.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/ws", h.Serve)
}

// Serve meng-upgrade koneksi HTTP menjadi WebSocket.
func (h *Handler) Serve(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.AuthUserFrom(r.Context())
	if !ok {
		httpx.Error(w, r, domain.ErrUnauthorized("token akses wajib disertakan pada koneksi WebSocket"))
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("gagal upgrade websocket", "error", err, "user_id", user.ID)
		return
	}

	client := newClient(h.hub, conn, user)
	h.hub.add(client)

	go client.writePump()
	client.readPump()
}
