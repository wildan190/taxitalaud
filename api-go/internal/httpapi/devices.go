package httpapi

import (
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

type registerDeviceBody struct {
	Token    string `json:"token"`
	Platform string `json:"platform"`
}

// registerDevice mendaftarkan token perangkat FCM milik pemanggil.
func (s *server) registerDevice(w http.ResponseWriter, r *http.Request) {
	var body registerDeviceBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	token := strings.TrimSpace(body.Token)
	if token == "" {
		httpx.Error(w, r, domain.ErrValidation("token perangkat wajib diisi"))
		return
	}
	platform := strings.TrimSpace(body.Platform)
	if platform == "" {
		platform = "android"
	}
	if err := s.deps.Devices.Upsert(r.Context(), &domain.DeviceToken{
		Token:    token,
		UserID:   authUser(r).ID,
		Platform: platform,
	}); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

type unregisterDeviceBody struct {
	Token string `json:"token"`
}

// unregisterDevice menghapus token perangkat FCM milik pemanggil.
func (s *server) unregisterDevice(w http.ResponseWriter, r *http.Request) {
	var body unregisterDeviceBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	token := strings.TrimSpace(body.Token)
	if token == "" {
		httpx.Error(w, r, domain.ErrValidation("token perangkat wajib diisi"))
		return
	}
	if err := s.deps.Devices.DeleteByToken(r.Context(), token); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
