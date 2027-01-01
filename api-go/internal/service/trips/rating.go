package trips

import (
	"context"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Rate mencatat penilaian penumpang atas perjalanan yang sudah selesai.
// Mengembalikan penilaian tersimpan beserta agregat rating driver terbaru.
func (s *Service) Rate(
	ctx context.Context,
	tripID string,
	actor Actor,
	score int,
	comment string,
) (*domain.TripRating, *domain.DriverRating, error) {
	if score < 1 || score > 5 {
		return nil, nil, domain.ErrValidation("penilaian harus bernilai 1 sampai 5")
	}

	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, nil, err
	}
	if actor.Role != domain.RolePassenger || trip.PassengerID != actor.ID {
		return nil, nil, domain.ErrForbidden("hanya penumpang perjalanan ini yang dapat menilai")
	}
	if trip.Status != domain.TripCompleted {
		return nil, nil, domain.ErrConflict(domain.CodeConflict, "perjalanan belum selesai sehingga belum dapat dinilai").
			WithDetail("trip_status", string(trip.Status))
	}
	if trip.DriverID == "" {
		return nil, nil, domain.ErrConflict(domain.CodeConflict, "perjalanan ini tidak memiliki driver untuk dinilai")
	}

	rating := &domain.TripRating{
		TripID:      trip.ID,
		PassengerID: trip.PassengerID,
		DriverID:    trip.DriverID,
		Score:       score,
		Comment:     strings.TrimSpace(comment),
	}
	aggregate, err := s.trips.AddRating(ctx, rating)
	if err != nil {
		return nil, nil, err
	}

	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     trip.ID,
		ActorID:    actor.ID,
		ActorRole:  string(actor.Role),
		FromStatus: domain.TripCompleted,
		ToStatus:   domain.TripCompleted,
		Payload:    map[string]any{"event": "trip_rated", "score": score},
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: trip.ID,
		Data: map[string]any{
			"event":          "trip_rated",
			"driver_id":      trip.DriverID,
			"score":          score,
			"driver_rating":  aggregate.Rating,
			"driver_ratings": aggregate.Count,
		},
	})
	return rating, aggregate, nil
}
