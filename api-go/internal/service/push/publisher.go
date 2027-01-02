package push

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// sendTimeout membatasi pengiriman push asinkron agar tidak menggantung.
const sendTimeout = 20 * time.Second

// enabler menandai sender yang dapat melaporkan status aktifnya.
type enabler interface {
	Enabled() bool
}

// Publisher membungkus publisher realtime dan menambahkan pengiriman notifikasi
// push FCM di samping event WebSocket.
type Publisher struct {
	inner  domain.EventPublisher
	sender domain.PushSender
	log    *slog.Logger
}

var _ domain.EventPublisher = (*Publisher)(nil)

// NewPublisher membungkus inner dengan dekorator push.
func NewPublisher(inner domain.EventPublisher, sender domain.PushSender, log *slog.Logger) *Publisher {
	if log == nil {
		log = slog.Default()
	}
	return &Publisher{inner: inner, sender: sender, log: log}
}

// PublishUser meneruskan event ke publisher dalam, lalu mengirim push secara
// asinkron agar jalur permintaan HTTP tidak tertahan.
func (p *Publisher) PublishUser(ctx context.Context, userID string, event domain.Event) error {
	err := p.inner.PublishUser(ctx, userID, event)

	if p.sender == nil {
		return err
	}
	if en, ok := p.sender.(enabler); ok && !en.Enabled() {
		return err
	}
	msg, ok := messageFor(userID, event)
	if !ok {
		return err
	}
	// context.WithoutCancel menjaga nilai konteks namun tidak ikut batal saat
	// permintaan selesai; tenggat 20 detik mencegah goroutine menggantung.
	base := context.WithoutCancel(ctx)
	go func() {
		sendCtx, cancel := context.WithTimeout(base, sendTimeout)
		defer cancel()
		_ = p.sender.SendToUser(sendCtx, userID, msg)
	}()
	return err
}

// PublishTrip hanya meneruskan ke publisher dalam (push bersifat per pengguna).
func (p *Publisher) PublishTrip(ctx context.Context, tripID string, event domain.Event) error {
	return p.inner.PublishTrip(ctx, tripID, event)
}

// PublishAdmins hanya meneruskan ke publisher dalam.
func (p *Publisher) PublishAdmins(ctx context.Context, event domain.Event) error {
	return p.inner.PublishAdmins(ctx, event)
}

// messageFor menyusun notifikasi push untuk satu pengguna berdasarkan event.
// Mengembalikan false bila event tidak relevan untuk pengguna tersebut.
func messageFor(userID string, event domain.Event) (domain.PushMessage, bool) {
	switch event.Type {
	case domain.EventTripUpdated:
		trip := tripFromEvent(event)
		if trip == nil {
			return domain.PushMessage{}, false
		}
		return tripMessage(userID, trip)
	case domain.EventTripOffer:
		offer := offerFromEvent(event)
		if offer == nil || offer.DriverID == "" || userID != offer.DriverID {
			return domain.PushMessage{}, false
		}
		passenger := offer.PassengerName
		if strings.TrimSpace(passenger) == "" {
			passenger = "Penumpang"
		}
		pickup := offer.PickupAddress
		if strings.TrimSpace(pickup) == "" {
			pickup = "titik jemput"
		}
		return domain.PushMessage{
			Title: "Order baru",
			Body:  fmt.Sprintf("Order dari %s • %s", passenger, pickup),
			Data: map[string]string{
				"type":    string(domain.EventTripOffer),
				"trip_id": offer.TripID,
			},
		}, true
	case domain.EventTripRequested:
		// Broadcast ke driver online bahwa ada penumpang sedang mencari.
		trip := tripFromEvent(event)
		if trip == nil {
			return domain.PushMessage{}, false
		}
		passenger := trip.PassengerName
		if strings.TrimSpace(passenger) == "" {
			passenger = "Penumpang"
		}
		pickup := trip.PickupAddress
		if strings.TrimSpace(pickup) == "" {
			pickup = "titik jemput"
		}
		return domain.PushMessage{
			Title: "Ada penumpang mencari",
			Body:  fmt.Sprintf("%s mencari driver • %s", passenger, pickup),
			Data: map[string]string{
				"type":    string(domain.EventTripRequested),
				"trip_id": trip.ID,
			},
		}, true
	default:
		return domain.PushMessage{}, false
	}
}

// tripMessage menyusun push untuk pembaruan status perjalanan.
func tripMessage(userID string, trip *domain.Trip) (domain.PushMessage, bool) {
	data := map[string]string{
		"type":    string(domain.EventTripUpdated),
		"trip_id": trip.ID,
		"status":  string(trip.Status),
	}

	if userID == trip.PassengerID {
		title, body, ok := passengerMessage(trip)
		if !ok {
			return domain.PushMessage{}, false
		}
		return domain.PushMessage{Title: title, Body: body, Data: data}, true
	}
	if trip.DriverID != "" && userID == trip.DriverID {
		title, body, ok := driverMessage(trip)
		if !ok {
			return domain.PushMessage{}, false
		}
		return domain.PushMessage{Title: title, Body: body, Data: data}, true
	}
	return domain.PushMessage{}, false
}

// passengerMessage menyusun judul/isi push untuk penumpang.
func passengerMessage(trip *domain.Trip) (string, string, bool) {
	switch trip.Status {
	case domain.TripRequested:
		return "Mencari driver", "Pesanan Anda sedang dicarikan driver terdekat.", true
	case domain.TripDriverAssigned:
		driver := trip.DriverName
		if strings.TrimSpace(driver) == "" {
			driver = "Driver"
		}
		return "Driver sudah dapat", fmt.Sprintf("%s menuju titik jemput Anda.", driver), true
	case domain.TripDriverArriving:
		return "Driver sudah dekat", "Driver Anda sebentar lagi sampai di titik jemput.", true
	case domain.TripInProgress:
		return "Perjalanan dimulai", "Perjalanan Anda sedang berjalan menuju tujuan.", true
	case domain.TripCompleted:
		return "Perjalanan selesai", "Terima kasih telah menggunakan Taxi Talaud.", true
	case domain.TripCancelled:
		reason := trip.CancelReason
		if strings.TrimSpace(reason) == "" {
			reason = "Perjalanan Anda dibatalkan."
		}
		return "Perjalanan dibatalkan", reason, true
	default:
		return "", "", false
	}
}

// driverMessage menyusun judul/isi push untuk driver. Driver hanya diberi tahu
// saat perjalanan selesai atau dibatalkan.
func driverMessage(trip *domain.Trip) (string, string, bool) {
	switch trip.Status {
	case domain.TripCompleted:
		return "Perjalanan selesai", "Perjalanan telah selesai.", true
	case domain.TripCancelled:
		reason := trip.CancelReason
		if strings.TrimSpace(reason) == "" {
			reason = "Penumpang membatalkan perjalanan."
		}
		return "Perjalanan dibatalkan", reason, true
	default:
		return "", "", false
	}
}

// tripFromEvent mengambil entitas trip dari data event.
func tripFromEvent(event domain.Event) *domain.Trip {
	switch data := event.Data.(type) {
	case *domain.Trip:
		return data
	case domain.Trip:
		trip := data
		return &trip
	default:
		return nil
	}
}

// offerFromEvent mengambil entitas tawaran dari data event.
func offerFromEvent(event domain.Event) *domain.Offer {
	switch data := event.Data.(type) {
	case *domain.Offer:
		return data
	case domain.Offer:
		offer := data
		return &offer
	default:
		return nil
	}
}
