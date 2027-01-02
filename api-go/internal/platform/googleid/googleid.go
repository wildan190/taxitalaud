// Package googleid memverifikasi ID token Google Sign-In di sisi server.
// Token yang dikirim aplikasi Android (diperoleh via Credential Manager dengan
// serverClientId) divalidasi ke endpoint tokeninfo resmi Google, lalu klaim
// `aud` dicocokkan dengan client ID OAuth milik aplikasi agar token aplikasi
// lain tidak dapat dipakai.
package googleid

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Identity adalah data akun Google yang sudah terverifikasi.
type Identity struct {
	Subject       string
	Email         string
	Name          string
	EmailVerified bool
}

// Verifier memverifikasi ID token Google dan mengembalikan identitas pemiliknya.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (Identity, error)
}

// TokenInfo memverifikasi ID token lewat endpoint tokeninfo resmi Google.
type TokenInfo struct {
	clientID string
	http     *http.Client
	endpoint string
}

// New membuat verifier. client nil memakai klien bawaan dengan batas waktu 10 dtk.
func New(clientID string, client *http.Client) *TokenInfo {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &TokenInfo{
		clientID: strings.TrimSpace(clientID),
		http:     client,
		endpoint: "https://oauth2.googleapis.com/tokeninfo",
	}
}

// tokenInfoResponse adalah subset respons tokeninfo yang dipakai.
type tokenInfoResponse struct {
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	EmailVerified string `json:"email_verified"`
}

// Verify memvalidasi ID token dan mengembalikan identitas pemiliknya.
func (t *TokenInfo) Verify(ctx context.Context, idToken string) (Identity, error) {
	if t.clientID == "" {
		return Identity{}, domain.ErrValidation("login Google belum dikonfigurasi pada server")
	}
	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return Identity{}, domain.ErrValidation("ID token Google wajib diisi")
	}

	endpoint := t.endpoint + "?id_token=" + url.QueryEscape(idToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Identity{}, err
	}
	res, err := t.http.Do(req)
	if err != nil {
		return Identity{}, domain.ErrUnauthorized("gagal memverifikasi token Google")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return Identity{}, domain.ErrUnauthorized("token Google tidak valid atau sudah kedaluwarsa")
	}

	var payload tokenInfoResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&payload); err != nil {
		return Identity{}, domain.ErrUnauthorized("respons verifikasi Google tidak dapat dibaca")
	}
	if payload.Aud != t.clientID {
		return Identity{}, domain.ErrUnauthorized("token Google bukan untuk aplikasi ini")
	}
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	if email == "" {
		return Identity{}, domain.ErrValidation("akun Google tidak menyertakan email")
	}
	return Identity{
		Subject:       payload.Sub,
		Email:         email,
		Name:          strings.TrimSpace(payload.Name),
		EmailVerified: payload.EmailVerified == "true" || payload.EmailVerified == "1",
	}, nil
}
