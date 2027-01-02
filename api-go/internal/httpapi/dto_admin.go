package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// Pembayaran
// ---------------------------------------------------------------------------

// paymentIntentResponse adalah hasil pembuatan niat pembayaran Midtrans untuk
// sebuah perjalanan. `channel` adalah kanal yang dipilih; `number`/`biller_code`/
// `qr_url` merinci instruksi Core API (kosong bila kanal memakai Snap/DANA),
// sedangkan `redirect_url` hanya terisi untuk kanal Snap (DANA).
type paymentIntentResponse struct {
	Provider    string                 `json:"provider"`
	Channel     domain.MidtransChannel `json:"channel"`
	Token       string                 `json:"token"`
	RedirectURL string                 `json:"redirect_url"`
	Number      string                 `json:"number"`
	BillerCode  string                 `json:"biller_code"`
	QRURL       string                 `json:"qr_url"`
	ExpiresAt   *time.Time             `json:"expires_at"`
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

type adminUserDTO struct {
	ID        string            `json:"id"`
	Email     string            `json:"email,omitempty"`
	Phone     string            `json:"phone,omitempty"`
	FullName  string            `json:"full_name"`
	Roles     []domain.Role     `json:"roles"`
	Status    domain.UserStatus `json:"status"`
	Driver    *driverDTO        `json:"driver,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type pricingDTO struct {
	ID              string             `json:"id"`
	VehicleType     domain.VehicleType `json:"vehicle_type"`
	BaseFare        int64              `json:"base_fare"`
	PerKM           int64              `json:"per_km"`
	PerMinute       int64              `json:"per_minute"`
	MinimumFare     int64              `json:"minimum_fare"`
	SurgeMultiplier float64            `json:"surge_multiplier"`
	CancelFee       int64              `json:"cancel_fee"`
	Active          bool               `json:"active"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type pricingListDTO struct {
	Items []pricingDTO `json:"items"`
}

// paymentSettingsDTO adalah konfigurasi pembayaran yang diatur admin.
type paymentSettingsDTO struct {
	CashActive         bool                   `json:"cash_active"`
	MidtransActive     bool                   `json:"midtrans_active"`
	WalletActive       bool                   `json:"wallet_active"`
	MidtransServerKey  string                 `json:"midtrans_server_key"`
	MidtransClientKey  string                 `json:"midtrans_client_key"`
	MidtransMerchantID string                 `json:"midtrans_merchant_id"`
	MidtransMode       domain.MidtransMode    `json:"midtrans_mode"`
	Methods            []domain.PaymentMethod `json:"methods"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

func toPaymentSettingsDTO(settings *domain.PaymentSettings) paymentSettingsDTO {
	return paymentSettingsDTO{
		CashActive:         settings.CashActive,
		MidtransActive:     settings.MidtransActive,
		WalletActive:       settings.WalletActive,
		MidtransServerKey:  settings.MidtransServerKey,
		MidtransClientKey:  settings.MidtransClientKey,
		MidtransMerchantID: settings.MidtransMerchantID,
		MidtransMode:       settings.MidtransMode,
		Methods:            settings.Methods(),
		UpdatedAt:          settings.UpdatedAt,
	}
}

type activeTripListDTO struct {
	Items []domain.ActiveTripPoint `json:"items"`
}

type auditDTO struct {
	ID        int64          `json:"id"`
	ActorID   string         `json:"actor_id"`
	ActorRole string         `json:"actor_role"`
	Action    string         `json:"action"`
	Entity    string         `json:"entity"`
	EntityID  string         `json:"entity_id"`
	Before    map[string]any `json:"before"`
	After     map[string]any `json:"after"`
	IP        string         `json:"ip"`
	CreatedAt time.Time      `json:"created_at"`
}

type auditListDTO struct {
	Items []auditDTO `json:"items"`
	Total int        `json:"total"`
}

type earningsDTO struct {
	Date           string    `json:"date"`
	TotalTrips     int       `json:"total_trips"`
	TotalFareIDR   int64     `json:"total_fare_idr"`
	CompletedTrips int       `json:"completed_trips"`
	CancelledTrips int       `json:"cancelled_trips"`
	Items          []tripDTO `json:"items"`
}

func toPricingDTO(pricing domain.Pricing) pricingDTO {
	return pricingDTO{
		ID: pricing.ID, VehicleType: pricing.VehicleType, BaseFare: pricing.BaseFare,
		PerKM: pricing.PerKM, PerMinute: pricing.PerMinute, MinimumFare: pricing.MinimumFare,
		SurgeMultiplier: pricing.SurgeMultiplier, CancelFee: pricing.CancelFee,
		Active: pricing.Active, UpdatedAt: pricing.UpdatedAt,
	}
}

func toPricingDTOs(items []domain.Pricing) []pricingDTO {
	out := make([]pricingDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toPricingDTO(item))
	}
	return out
}

func toAuditDTOs(items []domain.AuditEntry) []auditDTO {
	out := make([]auditDTO, 0, len(items))
	for _, entry := range items {
		out = append(out, auditDTO{
			ID: entry.ID, ActorID: entry.ActorID, ActorRole: entry.ActorRole,
			Action: entry.Action, Entity: entry.Entity, EntityID: entry.EntityID,
			Before: entry.Before, After: entry.After, IP: entry.IP, CreatedAt: entry.CreatedAt,
		})
	}
	return out
}

func toEarningsDTO(earnings domain.DriverEarnings) earningsDTO {
	return earningsDTO{
		Date:           earnings.Date.Format("2006-01-02"),
		TotalTrips:     earnings.TotalTrips,
		TotalFareIDR:   earnings.TotalFareIDR,
		CompletedTrips: earnings.CompletedTrips,
		CancelledTrips: earnings.CancelledTrips,
		Items:          toTripDTOs(earnings.Items),
	}
}

// toAdminUserDTO menyusun representasi akun untuk panel admin.
func toAdminUserDTO(user *domain.User, driver *domain.Driver) adminUserDTO {
	dto := adminUserDTO{
		ID: user.ID, Email: user.Email, Phone: user.Phone, FullName: user.FullName,
		Roles: user.Roles, Status: user.Status, CreatedAt: user.CreatedAt,
	}
	if driver != nil {
		converted := toDriverDTO(driver)
		dto.Driver = &converted
	}
	return dto
}
