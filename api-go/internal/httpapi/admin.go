package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/middleware"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

// adminActor menyusun jejak audit admin dari konteks request.
func adminActor(r *http.Request) admin.Actor {
	user := authUser(r)
	return admin.Actor{
		ID:        user.ID,
		Role:      user.ActiveRole,
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	}
}

// adminStats mengembalikan KPI dashboard hari berjalan.
func (s *server) adminStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.deps.Admin.Stats(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, stats)
}

// parseDriverStatuses menyaring status driver yang dikenal dari daftar string.
func parseDriverStatuses(raw []string) []domain.DriverStatus {
	out := make([]domain.DriverStatus, 0, len(raw))
	for _, item := range raw {
		status := domain.DriverStatus(strings.ToUpper(item))
		if status.Valid() {
			out = append(out, status)
		}
	}
	return out
}

// adminDrivers mengembalikan daftar driver untuk verifikasi.
func (s *server) adminDrivers(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	filter := domain.DriverFilter{
		Status:     parseDriverStatuses(queryList(r, "status")),
		Query:      queryString(r, "q"),
		OnlineOnly: queryBool(r, "online_only"),
		Limit:      limit,
		Offset:     offset,
	}
	if raw := upperOrEmpty(r, "vehicle_type"); raw != "" {
		vehicle, err := domain.ParseVehicleType(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		filter.VehicleType = &vehicle
	}

	items, total, summary, err := s.deps.Admin.Drivers(r.Context(), filter)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, driverPageDTO{
		Items: toDriverDTOs(items), Total: total, Limit: limit, Offset: offset, Summary: summary,
	})
}

// adminDriverDetail mengembalikan detail driver beserta dokumen verifikasi.
func (s *server) adminDriverDetail(w http.ResponseWriter, r *http.Request) {
	driver, documents, err := s.deps.Admin.DriverDetail(r.Context(), chi.URLParam(r, "driverId"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, driverDetailDTO{
		Driver:    toDriverDTO(driver),
		Documents: toDriverDocumentDTOs(documents),
	})
}

type adminVerifyDriverBody struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// adminVerifyDriver mengubah status verifikasi driver.
func (s *server) adminVerifyDriver(w http.ResponseWriter, r *http.Request) {
	var body adminVerifyDriverBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	status := domain.DriverStatus(strings.ToUpper(strings.TrimSpace(body.Status)))
	if !status.Valid() {
		httpx.Error(w, r, domain.ErrValidation("status driver tidak dikenal"))
		return
	}
	driver, err := s.deps.Admin.VerifyDriver(r.Context(), adminActor(r), chi.URLParam(r, "driverId"), status, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toDriverDTO(driver))
}

type adminCreateUserBody struct {
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	FullName string   `json:"full_name"`
	Password string   `json:"password"`
	Roles    []string `json:"roles"`
	Driver   *struct {
		LicenseNumber string `json:"license_number"`
		VehicleType   string `json:"vehicle_type"`
		VehiclePlate  string `json:"vehicle_plate"`
		VehicleBrand  string `json:"vehicle_brand"`
		VehicleColor  string `json:"vehicle_color"`
	} `json:"driver"`
}

// adminCreateUser membuat akun penumpang atau driver baru.
func (s *server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var body adminCreateUserBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	roles := make([]domain.Role, 0, len(body.Roles))
	for _, raw := range body.Roles {
		role, err := domain.ParseRole(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		roles = append(roles, role)
	}

	input := admin.CreateUserInput{
		Email:    body.Email,
		Phone:    body.Phone,
		FullName: body.FullName,
		Password: body.Password,
		Roles:    roles,
	}
	if body.Driver != nil {
		vehicle, err := domain.ParseVehicleType(body.Driver.VehicleType)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		input.Driver = &admin.DriverProfileInput{
			LicenseNumber: body.Driver.LicenseNumber,
			VehicleType:   vehicle,
			VehiclePlate:  body.Driver.VehiclePlate,
			VehicleBrand:  body.Driver.VehicleBrand,
			VehicleColor:  body.Driver.VehicleColor,
		}
	}

	user, driver, err := s.deps.Admin.CreateUser(r.Context(), adminActor(r), input)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toAdminUserDTO(user, driver))
}

// adminPricing mengembalikan seluruh konfigurasi tarif.
func (s *server) adminPricing(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Admin.Pricing(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, pricingListDTO{Items: toPricingDTOs(items)})
}

type adminPricingBody struct {
	VehicleType     string  `json:"vehicle_type"`
	BaseFare        int64   `json:"base_fare"`
	PerKM           int64   `json:"per_km"`
	PerMinute       int64   `json:"per_minute"`
	MinimumFare     int64   `json:"minimum_fare"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	CancelFee       int64   `json:"cancel_fee"`
	Active          *bool   `json:"active"`
}

// adminUpdatePricing menyimpan konfigurasi tarif satu jenis layanan.
func (s *server) adminUpdatePricing(w http.ResponseWriter, r *http.Request) {
	var body adminPricingBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	vehicle, err := domain.ParseVehicleType(body.VehicleType)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	surge := body.SurgeMultiplier
	if surge == 0 {
		surge = 1
	}
	active := true
	if body.Active != nil {
		active = *body.Active
	}

	updated, err := s.deps.Admin.UpdatePricing(r.Context(), adminActor(r), &domain.Pricing{
		VehicleType:     vehicle,
		BaseFare:        body.BaseFare,
		PerKM:           body.PerKM,
		PerMinute:       body.PerMinute,
		MinimumFare:     body.MinimumFare,
		SurgeMultiplier: surge,
		CancelFee:       body.CancelFee,
		Active:          active,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPricingDTO(*updated))
}

// adminPaymentSettings mengembalikan konfigurasi pembayaran yang berlaku.
func (s *server) adminPaymentSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.deps.Admin.PaymentSettings(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPaymentSettingsDTO(settings))
}

type adminPaymentSettingsBody struct {
	CashActive         *bool  `json:"cash_active"`
	MidtransActive     *bool  `json:"midtrans_active"`
	MidtransServerKey  string `json:"midtrans_server_key"`
	MidtransClientKey  string `json:"midtrans_client_key"`
	MidtransMerchantID string `json:"midtrans_merchant_id"`
	MidtransMode       string `json:"midtrans_mode"`
}

// adminUpdatePaymentSettings menyimpan konfigurasi pembayaran (midtrans & tunai).
func (s *server) adminUpdatePaymentSettings(w http.ResponseWriter, r *http.Request) {
	var body adminPaymentSettingsBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	mode := domain.MidtransMode(strings.ToUpper(strings.TrimSpace(body.MidtransMode)))
	if mode == "" {
		mode = domain.MidtransModeSandbox
	}
	if !mode.Valid() {
		httpx.Error(w, r, domain.ErrValidation("mode Midtrans harus SANDBOX atau PRODUCTION"))
		return
	}
	cash := true
	if body.CashActive != nil {
		cash = *body.CashActive
	}
	midtrans := false
	if body.MidtransActive != nil {
		midtrans = *body.MidtransActive
	}

	updated, err := s.deps.Admin.UpdatePaymentSettings(r.Context(), adminActor(r), &domain.PaymentSettings{
		CashActive:         cash,
		MidtransActive:     midtrans,
		MidtransServerKey:  body.MidtransServerKey,
		MidtransClientKey:  body.MidtransClientKey,
		MidtransMerchantID: body.MidtransMerchantID,
		MidtransMode:       mode,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPaymentSettingsDTO(updated))
}

// adminGeofence mengembalikan konfigurasi geofence yang berlaku.
func (s *server) adminGeofence(w http.ResponseWriter, r *http.Request) {
	geofence, err := s.deps.Admin.Geofence(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toGeofenceDTO(geofence))
}

type adminGeofenceBody struct {
	Polygons [][][2]float64 `json:"polygons"`
	BBox     *bboxDTO       `json:"bbox"`
}

// adminSaveGeofence menyimpan polygon geofence Talaud yang baru.
func (s *server) adminSaveGeofence(w http.ResponseWriter, r *http.Request) {
	var body adminGeofenceBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	polygons := make([]domain.Polygon, 0, len(body.Polygons))
	for _, ring := range body.Polygons {
		polygon := make(domain.Polygon, 0, len(ring))
		for _, point := range ring {
			polygon = append(polygon, domain.GeoPoint{Lat: point[0], Lng: point[1]})
		}
		polygons = append(polygons, polygon)
	}

	input := &domain.Geofence{Name: domain.GeofenceNameTalaud, Polygons: polygons}
	if body.BBox != nil {
		input.BBox = domain.BoundingBox{
			MinLat: body.BBox.MinLat, MinLng: body.BBox.MinLng,
			MaxLat: body.BBox.MaxLat, MaxLng: body.BBox.MaxLng,
		}
	}

	updated, err := s.deps.Admin.SaveGeofence(r.Context(), adminActor(r), input)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toGeofenceDTO(updated))
}

// adminMonitoring mengembalikan titik trip aktif untuk peta monitoring.
func (s *server) adminMonitoring(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Admin.Monitoring(r.Context(), queryString(r, "island"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if items == nil {
		items = []domain.ActiveTripPoint{}
	}
	if limit := queryInt(r, "limit", 50, 200); limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	httpx.JSON(w, r, http.StatusOK, activeTripListDTO{Items: items})
}

// adminTrips mengembalikan daftar trip dengan saringan lengkap.
func (s *server) adminTrips(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 200)
	offset := queryInt(r, "offset", 0, 0)

	filter := domain.TripFilter{
		DriverID: queryString(r, "driver_id"),
		Island:   queryString(r, "island"),
		Limit:    limit,
		Offset:   offset,
	}
	if raw := upperOrEmpty(r, "status"); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			status := domain.TripStatus(strings.TrimSpace(item))
			if status.Valid() {
				filter.Status = append(filter.Status, status)
			}
		}
	}
	if raw := upperOrEmpty(r, "vehicle_type"); raw != "" {
		vehicle, err := domain.ParseVehicleType(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		filter.VehicleType = &vehicle
	}
	if raw := queryString(r, "from"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.Error(w, r, domain.ErrValidation("format from harus RFC3339"))
			return
		}
		filter.From = &parsed
	}
	if raw := queryString(r, "to"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.Error(w, r, domain.ErrValidation("format to harus RFC3339"))
			return
		}
		filter.To = &parsed
	}

	items, total, err := s.deps.Admin.Trips(r.Context(), filter)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripPageDTO{
		Items: toTripDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

// adminAudit mengembalikan riwayat catatan audit.
func (s *server) adminAudit(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 200)
	offset := queryInt(r, "offset", 0, 0)

	entries, total, err := s.deps.Admin.Audit(
		r.Context(), queryString(r, "entity"), queryString(r, "entity_id"), limit, offset,
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, auditListDTO{Items: toAuditDTOs(entries), Total: total})
}

// adminAnnouncements mengembalikan seluruh pengumuman.
func (s *server) adminAnnouncements(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 100)
	items, err := s.deps.Admin.Announcements(r.Context(), false, limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, announcementListDTO{Items: toAnnouncementDTOs(items)})
}

type adminAnnouncementBody struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Audience string `json:"audience"`
	Severity string `json:"severity"`
}

// adminCreateAnnouncement membuat pengumuman operasional baru.
func (s *server) adminCreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	var body adminAnnouncementBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	announcement, err := s.deps.Admin.CreateAnnouncement(r.Context(), adminActor(r), admin.AnnouncementInput{
		Title:    body.Title,
		Body:     body.Body,
		Audience: body.Audience,
		Severity: body.Severity,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toAnnouncementDTO(*announcement))
}

// adminPOIs mengembalikan daftar titik penting (termasuk nonaktif) untuk admin.
func (s *server) adminPOIs(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 200)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Admin.POIs(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, poiPageDTO{
		Items: toPOIDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

type adminPOIBody struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Island   string  `json:"island"`
	Address  string  `json:"address"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
}

// adminCreatePOI membuat titik penting baru.
func (s *server) adminCreatePOI(w http.ResponseWriter, r *http.Request) {
	var body adminPOIBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	poi, err := s.deps.Admin.CreatePOI(r.Context(), adminActor(r), admin.POIInput{
		Name: body.Name, Category: body.Category, Island: body.Island,
		Address: body.Address, Lat: body.Lat, Lng: body.Lng,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toPOIDTO(*poi))
}

// adminUpdatePOI mengubah titik penting yang sudah ada.
func (s *server) adminUpdatePOI(w http.ResponseWriter, r *http.Request) {
	var body adminPOIBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	poi, err := s.deps.Admin.UpdatePOI(r.Context(), adminActor(r), chi.URLParam(r, "poiId"), admin.POIInput{
		Name: body.Name, Category: body.Category, Island: body.Island,
		Address: body.Address, Lat: body.Lat, Lng: body.Lng,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPOIDTO(*poi))
}

// adminDeletePOI menghapus titik penting.
func (s *server) adminDeletePOI(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Admin.DeletePOI(r.Context(), adminActor(r), chi.URLParam(r, "poiId")); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
