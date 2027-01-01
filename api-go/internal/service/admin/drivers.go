package admin

import (
	"context"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Drivers mengambil daftar driver beserta total baris dan ringkasan status.
func (s *Service) Drivers(ctx context.Context, f domain.DriverFilter) ([]domain.Driver, int, domain.DriverSummary, error) {
	items, total, err := s.drivers.List(ctx, f)
	if err != nil {
		return nil, 0, domain.DriverSummary{}, err
	}
	summary, err := s.drivers.Summary(ctx)
	if err != nil {
		return nil, 0, domain.DriverSummary{}, err
	}
	return items, total, summary, nil
}

// DriverDetail mengambil profil driver beserta berkas verifikasinya.
func (s *Service) DriverDetail(ctx context.Context, driverID string) (*domain.Driver, []domain.DriverDocument, error) {
	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return nil, nil, err
	}
	documents, err := s.drivers.Documents(ctx, driverID)
	if err != nil {
		return nil, nil, err
	}
	return driver, documents, nil
}

// VerifyDriver mengubah status verifikasi driver. Driver yang tidak lagi
// disetujui dipaksa offline agar tidak menerima order.
func (s *Service) VerifyDriver(ctx context.Context, actor Actor, driverID string, status domain.DriverStatus, note string) (*domain.Driver, error) {
	if !status.Valid() {
		return nil, domain.ErrValidation("status driver tidak dikenal")
	}
	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return nil, err
	}

	before := map[string]any{"status": string(driver.Status), "is_online": driver.IsOnline}
	if err := s.drivers.SetStatus(ctx, driverID, status); err != nil {
		return nil, err
	}
	if !status.CanGoOnline() && driver.IsOnline {
		if err := s.drivers.SetOnline(ctx, driverID, false); err != nil {
			return nil, err
		}
		if err := s.geo.Remove(ctx, driverID); err != nil {
			return nil, err
		}
		driver.IsOnline = false
	}
	driver.Status = status

	s.record(ctx, actor, "driver.verify", "driver", driverID, before, map[string]any{
		"status": string(status), "note": note,
	})
	_ = s.pub.PublishUser(ctx, driverID, domain.Event{
		Type: domain.EventDriverStatus, UserID: driverID,
		Data: map[string]any{"status": string(status), "note": note},
	})
	return driver, nil
}
