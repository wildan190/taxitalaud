package trips

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Create membuat trip baru lalu menawarkannya ke driver terdekat.
func (s *Service) Create(ctx context.Context, passengerID string, in CreateInput) (*domain.Trip, int, error) {
	if !in.VehicleType.Valid() {
		return nil, 0, domain.ErrValidation("jenis kendaraan tidak dikenal")
	}
	// Layanan antar paket wajib mencantumkan keterangan barang yang dikirim.
	if in.VehicleType.IsDelivery() && strings.TrimSpace(in.CargoDescription) == "" {
		return nil, 0, domain.ErrValidation("keterangan barang wajib diisi untuk GoKirim")
	}
	// Charter laut wajib memilih jenis perahu.
	boatType := ""
	if in.VehicleType.NeedsBoatType() {
		parsed, err := domain.ParseBoatType(in.BoatType)
		if err != nil {
			return nil, 0, err
		}
		boatType = string(parsed)
	}
	if err := s.geofence.EnsureInside(ctx, in.Pickup, in.Dropoff); err != nil {
		return nil, 0, err
	}

	active, err := s.trips.ActiveByPassenger(ctx, passengerID)
	if err == nil && active != nil {
		return nil, 0, domain.ErrConflict(domain.CodeConflict, "masih ada perjalanan aktif").
			WithDetail("active_trip_id", active.ID)
	}
	if err != nil && domain.AsAPIError(err).Code != domain.CodeNotFound {
		return nil, 0, err
	}

	pricing, err := s.pricing.ByVehicleType(ctx, in.VehicleType)
	if err != nil {
		return nil, 0, err
	}
	paymentMethod, err := s.resolvePaymentMethod(ctx, in.PaymentMethod)
	if err != nil {
		return nil, 0, err
	}
	passenger, err := s.users.ByID(ctx, passengerID)
	if err != nil {
		return nil, 0, err
	}

	distance, duration := s.rideMetrics(ctx, in.Pickup, in.Dropoff)
	quote := pricing.QuoteFromDistance(distance, duration)
	now := s.clock.Now()

	// Voucher opsional: bila kode diisi, validasi dan potong tarif.
	voucher, discount, err := s.resolveVoucher(ctx, in.VoucherCode, quote.Total)
	if err != nil {
		return nil, 0, err
	}
	// Tarif penuh adalah hak driver (tidak dikurangi poin).
	driverFare := quote.Total - discount
	if driverFare < 0 {
		driverFare = 0
	}

	// Poin bonus (opt-in): bila penumpang mengaktifkannya, poin dipakai sebanyak
	// mungkin untuk memotong yang dibayar penumpang (1 poin = Rp1), tanpa membuat
	// tarif menjadi negatif. Bila tidak diaktifkan, poin sama sekali tidak dipakai.
	pointsRedeemed := s.redeemablePoints(ctx, passengerID, driverFare, in.UsePoints)
	pointsDiscount := pointsRedeemed * domain.PointValueIDR
	fare := driverFare - pointsDiscount
	if fare < 0 {
		fare = 0
	}

	paymentStatus := domain.PaymentStatusNone
	// Bayar memakai saldo dompet: potong saldo lebih dulu agar penumpang tanpa
	// saldo cukup tidak bisa memesan. Bila penyimpanan trip gagal, saldo
	// dikembalikan.
	if paymentMethod == domain.PaymentMethodWallet && fare > 0 {
		if _, err := s.wallets.Debit(ctx, passengerID, fare); err != nil {
			return nil, 0, err
		}
		paymentStatus = domain.PaymentStatusPaid
	}

	trip := &domain.Trip{
		ID:                  uuid.NewString(),
		PassengerID:         passengerID,
		PassengerName:       passenger.FullName,
		Status:              domain.TripRequested,
		VehicleType:         in.VehicleType,
		Pickup:              in.Pickup,
		PickupAddress:       in.PickupAddress,
		Dropoff:             in.Dropoff,
		DropoffAddress:      in.DropoffAddress,
		DistanceKM:          distance,
		DurationMin:         duration,
		FareIDR:             fare,
		DiscountIDR:         discount,
		CargoDescription:    strings.TrimSpace(in.CargoDescription),
		CargoRecipientName:  strings.TrimSpace(in.CargoRecipientName),
		CargoRecipientPhone: strings.TrimSpace(in.CargoRecipientPhone),
		BoatType:            boatType,
		PointsRedeemed:      pointsRedeemed,
		PointsDiscountIDR:   pointsDiscount,
		DriverFareIDR:       driverFare,
		Quote:               quote,
		PaymentMethod:       paymentMethod,
		PaymentStatus:       paymentStatus,
		RequestedAt:         now,
	}
	if voucher != nil {
		trip.VoucherCode = voucher.Code
	}
	if err := s.trips.Create(ctx, trip); err != nil {
		// Kembalikan saldo yang sudah terpotong bila pesanan gagal tersimpan.
		if paymentMethod == domain.PaymentMethodWallet && fare > 0 {
			_, _ = s.wallets.Credit(ctx, passengerID, fare)
		}
		return nil, 0, err
	}
	// Potong poin setelah pesanan tersimpan agar mutasi dapat menautkan trip.
	if pointsRedeemed > 0 && s.points != nil {
		_, _ = s.points.Debit(ctx, passengerID, pointsRedeemed, trip.ID, domain.PointReasonRedeem)
	}
	// Tandai voucher terpakai hanya setelah pesanan berhasil tersimpan.
	if voucher != nil {
		_ = s.vouchers.IncrementUsed(ctx, voucher.ID)
	}
	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     trip.ID,
		ActorID:    passengerID,
		ActorRole:  string(domain.RolePassenger),
		FromStatus: domain.TripStatus(""),
		ToStatus:   domain.TripRequested,
	})

	offered, offerErr := s.dispatch.Offer(ctx, trip)

	_ = s.pub.PublishUser(ctx, passengerID, domain.Event{
		Type: domain.EventTripUpdated, TripID: trip.ID, UserID: passengerID, Data: trip,
	})
	// Beri tahu seluruh driver online bahwa ada penumpang mencari, di luar
	// tawaran langsung per driver (trip.offer) yang dikirim dispatch.
	s.notifyDriversSearching(ctx, trip)
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: trip.ID,
		Data: map[string]any{"event": "trip_requested", "vehicle_type": trip.VehicleType, "offered_drivers": offered},
	})
	if offerErr != nil {
		return trip, offered, nil
	}
	return trip, offered, nil
}

// passengerSearchBroadcastLimit membatasi jumlah driver yang diberi tahu saat
// ada penumpang mencari, sebagai jaring pengaman agar push tidak membanjir.
const passengerSearchBroadcastLimit = 500

// notifyDriversSearching memberi tahu seluruh driver online dengan jenis
// kendaraan yang sama bahwa ada penumpang sedang mencari driver. Pengiriman
// push FCM ditangani dekorator publisher; koneksi WebSocket hanya menerima
// peristiwa ini bila driver sedang tersambung.
func (s *Service) notifyDriversSearching(ctx context.Context, trip *domain.Trip) {
	vehicle := trip.VehicleType
	drivers, _, err := s.drivers.List(ctx, domain.DriverFilter{
		OnlineOnly:  true,
		VehicleType: &vehicle,
		Limit:       passengerSearchBroadcastLimit,
	})
	if err != nil {
		return
	}
	for _, driver := range drivers {
		if driver.UserID == "" {
			continue
		}
		_ = s.pub.PublishUser(ctx, driver.UserID, domain.Event{
			Type:   domain.EventTripRequested,
			TripID: trip.ID,
			UserID: driver.UserID,
			Data:   trip,
		})
	}
}

// redeemablePoints menentukan berapa poin yang dapat ditukar penumpang untuk
// memotong harga. Poin hanya dipakai bila penumpang mengaktifkannya (opt-in);
// jumlahnya dibatasi saldo yang dimiliki dan tarif yang dibayar (1 poin = Rp1)
// agar harga tidak pernah negatif.
func (s *Service) redeemablePoints(ctx context.Context, passengerID string, fareIDR int64, enabled bool) int64 {
	if !enabled || s.points == nil || fareIDR <= 0 {
		return 0
	}
	account, err := s.points.Get(ctx, passengerID)
	if err != nil || account == nil || account.Balance <= 0 {
		return 0
	}
	max := fareIDR / domain.PointValueIDR
	if account.Balance < max {
		return account.Balance
	}
	return max
}

// resolvePaymentMethod menentukan metode pembayaran sebuah trip. Metode kosong
// berarti penumpang memakai metode aktif pertama yang tersedia.
func (s *Service) resolvePaymentMethod(ctx context.Context, requested domain.PaymentMethod) (domain.PaymentMethod, error) {
	settings, err := s.payments.Get(ctx)
	if err != nil {
		return "", err
	}
	if !requested.Valid() {
		methods := settings.Methods()
		if len(methods) == 0 {
			return "", domain.ErrConflict(domain.CodeConflict, "belum ada metode pembayaran yang aktif")
		}
		return methods[0], nil
	}
	if !settings.Allow(requested) {
		return "", domain.ErrValidation("metode pembayaran " + string(requested) + " sedang tidak tersedia")
	}
	return requested, nil
}
