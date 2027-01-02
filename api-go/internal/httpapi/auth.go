package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/auth"
)

type loginRequest struct {
	Login    string       `json:"login"`
	Password string       `json:"password"`
	Role     *domain.Role `json:"role"`
}

// login memverifikasi email/telepon + kata sandi lalu menerbitkan sesi.
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if req.Role != nil && !req.Role.Valid() {
		httpx.Error(w, r, domain.ErrValidation("peran tidak dikenal"))
		return
	}
	session, err := s.deps.Auth.Login(r.Context(), req.Login, req.Password, req.Role)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

type registerRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	// Role opsional: PASSENGER (bawaan) atau DRIVER.
	Role   string `json:"role"`
	Driver *struct {
		LicenseNumber    string `json:"license_number"`
		VehicleType      string `json:"vehicle_type"`
		VehiclePlate     string `json:"vehicle_plate"`
		VehicleBrand     string `json:"vehicle_brand"`
		VehicleColor     string `json:"vehicle_color"`
		CanServeDelivery bool   `json:"can_serve_delivery"`
	} `json:"driver"`
}

// register membuat akun baru (penumpang atau driver) lalu menerbitkan sesi.
func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}

	input := auth.RegisterInput{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}
	if strings.TrimSpace(req.Role) != "" {
		role, err := domain.ParseRole(req.Role)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		input.Role = role
	}
	if req.Driver != nil {
		vehicle, err := domain.ParseVehicleType(req.Driver.VehicleType)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		input.Driver = &auth.RegisterDriverInput{
			LicenseNumber:    req.Driver.LicenseNumber,
			VehicleType:      vehicle,
			VehiclePlate:     req.Driver.VehiclePlate,
			VehicleBrand:     req.Driver.VehicleBrand,
			VehicleColor:     req.Driver.VehicleColor,
			CanServeDelivery: req.Driver.CanServeDelivery,
		}
	}

	session, err := s.deps.Auth.Register(r.Context(), input)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

type googleLoginRequest struct {
	IDToken string `json:"id_token"`
}

// googleLogin menukar ID token Google dengan sesi. Akun penumpang dibuat
// otomatis bila emailnya belum terdaftar (login atau daftar lewat Google).
func (s *server) googleLogin(w http.ResponseWriter, r *http.Request) {
	var req googleLoginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, err)
		return
	}
	ident, err := s.deps.Google.Verify(r.Context(), req.IDToken)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := s.deps.Auth.LoginWithGoogle(r.Context(), auth.GoogleIdentity{
		Subject:       ident.Subject,
		Email:         ident.Email,
		Name:          ident.Name,
		EmailVerified: ident.EmailVerified,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

type otpRequestBody struct {
	Phone string `json:"phone"`
}

type otpRequestResponse struct {
	ExpiresAt time.Time `json:"expires_at"`
	DevCode   string    `json:"dev_code,omitempty"`
}

// requestOTP membuat kode OTP untuk login melalui telepon.
func (s *server) requestOTP(w http.ResponseWriter, r *http.Request) {
	var body otpRequestBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	result, err := s.deps.Auth.RequestOTP(r.Context(), body.Phone)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, otpRequestResponse{
		ExpiresAt: result.ExpiresAt,
		DevCode:   result.DevCode,
	})
}

type otpVerifyBody struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

// verifyOTP menukar kode OTP dengan sesi.
func (s *server) verifyOTP(w http.ResponseWriter, r *http.Request) {
	var body otpVerifyBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := s.deps.Auth.VerifyOTP(r.Context(), body.Phone, body.Code)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

type refreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

// refresh menukar refresh token dengan sesi baru.
func (s *server) refresh(w http.ResponseWriter, r *http.Request) {
	var body refreshBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := s.deps.Auth.Refresh(r.Context(), body.RefreshToken)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

type switchRoleBody struct {
	Role string `json:"role"`
}

// switchRole mengubah peran aktif akun.
func (s *server) switchRole(w http.ResponseWriter, r *http.Request) {
	var body switchRoleBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	role, err := domain.ParseRole(body.Role)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	session, err := s.deps.Auth.SwitchRole(r.Context(), authUser(r).ID, role)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toAuthSession(session, s.deps.Config.AccessTokenTTL))
}

// logout mencabut refresh token yang dikirim.
func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	var body refreshBody
	if err := decodeOptional(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.deps.Auth.Logout(r.Context(), body.RefreshToken); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// me mengembalikan profil akun yang sedang login.
func (s *server) me(w http.ResponseWriter, r *http.Request) {
	profile, err := s.deps.Auth.Me(r.Context(), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	response := meResponse{
		User:   profile.User,
		Email:  profile.Email,
		Phone:  profile.Phone,
		Status: profile.Status,
	}
	if profile.Driver != nil {
		driver := toDriverDTO(profile.Driver)
		response.Driver = &driver
	}
	httpx.JSON(w, r, http.StatusOK, response)
}
