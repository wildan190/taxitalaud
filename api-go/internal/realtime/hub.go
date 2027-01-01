// Package realtime menyediakan hub WebSocket untuk pembaruan trip dan
// pemantauan driver secara langsung.
//
// Catatan skala: hub ini menyimpan koneksi di memori sehingga cocok untuk
// satu instance API. Bila API diperbanyak (horizontal scaling), ganti
// implementasi domain.EventPublisher dengan versi berbasis Redis Pub/Sub
// tanpa mengubah package trips/drivers.
package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

const (
	clientSendBuffer = 64
	writeWait        = 10 * time.Second
	pongWait         = 60 * time.Second
	pingPeriod       = 25 * time.Second
	maxMessageBytes  = 8 << 10
)

// Hub mengelola seluruh koneksi WebSocket aktif.
type Hub struct {
	log *slog.Logger

	mu     sync.RWMutex
	users  map[string]map[*Client]struct{}
	trips  map[string]map[*Client]struct{}
	admins map[*Client]struct{}
	closed bool
}

// NewHub membuat hub baru.
func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		log:    log,
		users:  map[string]map[*Client]struct{}{},
		trips:  map[string]map[*Client]struct{}{},
		admins: map[*Client]struct{}{},
	}
}

var _ domain.EventPublisher = (*Hub)(nil)

// PublishUser mengirim peristiwa ke seluruh koneksi milik satu akun.
func (h *Hub) PublishUser(_ context.Context, userID string, event domain.Event) error {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.users[userID]))
	for client := range h.users[userID] {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	h.dispatch(event, targets)
	return nil
}

// PublishTrip mengirim peristiwa ke klien yang berlangganan sebuah trip.
func (h *Hub) PublishTrip(_ context.Context, tripID string, event domain.Event) error {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.trips[tripID]))
	for client := range h.trips[tripID] {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	h.dispatch(event, targets)
	return nil
}

// PublishAdmins mengirim peristiwa ke seluruh sesi admin yang terhubung.
func (h *Hub) PublishAdmins(_ context.Context, event domain.Event) error {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.admins))
	for client := range h.admins {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	h.dispatch(event, targets)
	return nil
}

// dispatch mengirim event ke daftar klien unik.
func (h *Hub) dispatch(event domain.Event, clients []*Client) {
	if len(clients) == 0 {
		return
	}
	if event.At.IsZero() {
		event.At = time.Now()
	}
	payload, err := json.Marshal(event)
	if err != nil {
		h.log.Error("gagal serialisasi event realtime", "error", err, "type", event.Type)
		return
	}

	seen := make(map[*Client]struct{}, len(clients))
	for _, client := range clients {
		if _, ok := seen[client]; ok {
			continue
		}
		seen[client] = struct{}{}
		client.enqueue(payload)
	}
}

// Connections melaporkan jumlah koneksi aktif (dipakai endpoint kesehatan).
func (h *Hub) Connections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	total := len(h.admins)
	for _, set := range h.users {
		total += len(set)
	}
	return total
}

// Close menutup seluruh koneksi saat server berhenti.
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	clients := make([]*Client, 0)
	for _, set := range h.users {
		for client := range set {
			clients = append(clients, client)
		}
	}
	for client := range h.admins {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	for _, client := range clients {
		client.close()
	}
}

func (h *Hub) add(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return
	}
	if h.users[client.user.ID] == nil {
		h.users[client.user.ID] = map[*Client]struct{}{}
	}
	h.users[client.user.ID][client] = struct{}{}

	if client.user.HasRole(domain.RoleAdmin) {
		h.admins[client] = struct{}{}
	}
}

func (h *Hub) remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if set, ok := h.users[client.user.ID]; ok {
		delete(set, client)
		if len(set) == 0 {
			delete(h.users, client.user.ID)
		}
	}
	delete(h.admins, client)

	for tripID := range client.trips() {
		if set, ok := h.trips[tripID]; ok {
			delete(set, client)
			if len(set) == 0 {
				delete(h.trips, tripID)
			}
		}
	}
}

func (h *Hub) subscribe(client *Client, tripID string) {
	if tripID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.trips[tripID] == nil {
		h.trips[tripID] = map[*Client]struct{}{}
	}
	h.trips[tripID][client] = struct{}{}
	client.addTrip(tripID)
}

func (h *Hub) unsubscribe(client *Client, tripID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if set, ok := h.trips[tripID]; ok {
		delete(set, client)
		if len(set) == 0 {
			delete(h.trips, tripID)
		}
	}
	client.removeTrip(tripID)
}
