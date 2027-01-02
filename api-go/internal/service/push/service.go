// Package push mengirim notifikasi push ke perangkat pengguna melalui FCM
// HTTP v1. Token akses OAuth2 dicetak sendiri dari kredensial service account
// Google (JWT RS256) memakai pustaka standar Go, tanpa SDK eksternal.
package push

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

const (
	defaultTokenURI   = "https://oauth2.googleapis.com/token"
	fcmScope          = "https://www.googleapis.com/auth/firebase.messaging"
	fcmEndpointFormat = "https://fcm.googleapis.com/v1/projects/%s/messages:send"
	fcmChannelID      = "trip_updates"
)

// Options menampung kredensial service account Google untuk FCM.
type Options struct {
	ProjectID     string
	ClientEmail   string
	PrivateKeyPEM string
	TokenURI      string
}

// Sender mengirim notifikasi push melalui FCM HTTP v1.
type Sender struct {
	tokens domain.DeviceTokenRepository
	log    *slog.Logger

	projectID   string
	clientEmail string
	privateKey  *rsa.PrivateKey
	tokenURI    string
	httpClient  *http.Client

	mu           sync.Mutex
	cachedToken  string
	cachedExpiry time.Time
}

var _ domain.PushSender = (*Sender)(nil)

// New membuat sender FCM. Mengembalikan error hanya bila kredensial ada namun
// cacat (mis. kunci privat tidak dapat diurai).
func New(opts Options, tokens domain.DeviceTokenRepository, log *slog.Logger) (*Sender, error) {
	if log == nil {
		log = slog.Default()
	}
	tokenURI := strings.TrimSpace(opts.TokenURI)
	if tokenURI == "" {
		tokenURI = defaultTokenURI
	}
	key, err := parsePrivateKey(opts.PrivateKeyPEM)
	if err != nil {
		return nil, err
	}
	return &Sender{
		tokens:      tokens,
		log:         log,
		projectID:   strings.TrimSpace(opts.ProjectID),
		clientEmail: strings.TrimSpace(opts.ClientEmail),
		privateKey:  key,
		tokenURI:    tokenURI,
		httpClient:  &http.Client{Timeout: 15 * time.Second},
	}, nil
}

// NewDisabled membuat sender yang tidak melakukan apa pun; dipakai saat
// kredensial FCM tidak tersedia.
func NewDisabled(log *slog.Logger) *Sender {
	if log == nil {
		log = slog.Default()
	}
	return &Sender{log: log}
}

// Enabled melaporkan apakah pengiriman push aktif.
func (s *Sender) Enabled() bool {
	return s != nil && s.privateKey != nil && s.projectID != "" && s.clientEmail != ""
}

// SendToUser mengirim notifikasi ke seluruh perangkat milik satu pengguna.
// Token yang tidak lagi terdaftar di FCM dihapus (best-effort). Kegagalan pada
// satu token tidak menggagalkan pengiriman ke token lain.
func (s *Sender) SendToUser(ctx context.Context, userID string, msg domain.PushMessage) error {
	if !s.Enabled() {
		return nil
	}
	tokens, err := s.tokens.ListByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("daftar token perangkat: %w", err)
	}
	if len(tokens) == 0 {
		return nil
	}

	bearer, err := s.bearerToken(ctx)
	if err != nil {
		return err
	}

	var stale []string
	for _, device := range tokens {
		dead, sendErr := s.send(ctx, bearer, device.Token, msg)
		if sendErr != nil {
			s.log.Warn("kirim push gagal", "user_id", userID, "error", sendErr)
			continue
		}
		if dead {
			stale = append(stale, device.Token)
		}
	}
	if len(stale) > 0 {
		if err := s.tokens.DeleteByTokens(ctx, stale); err != nil {
			s.log.Warn("hapus token perangkat kedaluwarsa gagal", "user_id", userID, "error", err)
		}
	}
	return nil
}

// fcmRequest adalah amplop permintaan FCM HTTP v1.
type fcmRequest struct {
	Message fcmMessage `json:"message"`
}

type fcmMessage struct {
	Token        string            `json:"token"`
	Notification fcmNotification   `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Android      fcmAndroid        `json:"android"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type fcmAndroid struct {
	Priority     string          `json:"priority"`
	Notification fcmAndroidNotif `json:"notification"`
}

type fcmAndroidNotif struct {
	ChannelID string `json:"channel_id"`
	Sound     string `json:"sound"`
}

// send mengirim satu pesan ke satu token. Nilai dead=true menandakan token
// sudah tidak berlaku sehingga layak dihapus dari penyimpanan.
func (s *Sender) send(ctx context.Context, bearer, token string, msg domain.PushMessage) (bool, error) {
	payload, err := json.Marshal(fcmRequest{Message: fcmMessage{
		Token:        token,
		Notification: fcmNotification{Title: msg.Title, Body: msg.Body},
		Data:         msg.Data,
		Android: fcmAndroid{
			Priority:     "HIGH",
			Notification: fcmAndroidNotif{ChannelID: fcmChannelID, Sound: "default"},
		},
	}})
	if err != nil {
		return false, fmt.Errorf("susun pesan FCM: %w", err)
	}

	endpoint := fmt.Sprintf(fcmEndpointFormat, s.projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return false, fmt.Errorf("susun permintaan FCM: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("kirim permintaan FCM: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusOK {
		return false, nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusNotFound || isStaleError(body) {
		return true, nil
	}
	return false, fmt.Errorf("FCM menolak pesan: status %d", resp.StatusCode)
}

// isStaleError mendeteksi token yang tidak lagi terdaftar dari respons error FCM.
func isStaleError(body []byte) bool {
	var out struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return false
	}
	switch out.Error.Status {
	case "UNREGISTERED", "NOT_FOUND", "INVALID_ARGUMENT":
		return true
	}
	for _, detail := range out.Error.Details {
		switch detail.ErrorCode {
		case "UNREGISTERED", "NOT_FOUND", "INVALID_ARGUMENT":
			return true
		}
	}
	return false
}

// bearerToken mengembalikan token akses FCM yang masih berlaku, mencetak ulang
// bila cache sudah mendekati kedaluwarsa.
func (s *Sender) bearerToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.cachedToken != "" && time.Now().Before(s.cachedExpiry) {
		token := s.cachedToken
		s.mu.Unlock()
		return token, nil
	}
	s.mu.Unlock()

	token, expiry, err := s.mintToken(ctx)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.cachedToken = token
	s.cachedExpiry = expiry
	s.mu.Unlock()
	return token, nil
}

// mintToken mencetak token akses OAuth2 lewat alur JWT-bearer service account.
func (s *Sender) mintToken(ctx context.Context) (string, time.Time, error) {
	now := time.Now()
	assertion, err := s.signJWT(jwtClaims{
		Iss:   s.clientEmail,
		Scope: fcmScope,
		Aud:   s.tokenURI,
		Iat:   now.Unix(),
		Exp:   now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", assertion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("susun permintaan token: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("ambil token akses FCM: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("baca respons token: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", time.Time{}, fmt.Errorf("token akses FCM gagal: status %d", resp.StatusCode)
	}

	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", time.Time{}, fmt.Errorf("urai respons token: %w", err)
	}
	if out.AccessToken == "" {
		return "", time.Time{}, fmt.Errorf("token akses FCM kosong")
	}
	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = time.Hour
	}
	// Cache hingga satu menit sebelum kedaluwarsa agar tidak memakai token
	// yang hampir habis masa berlakunya.
	return out.AccessToken, now.Add(ttl - time.Minute), nil
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type jwtClaims struct {
	Iss   string `json:"iss"`
	Scope string `json:"scope"`
	Aud   string `json:"aud"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
}

// signJWT membentuk dan menandatangani JWT RS256 untuk alur JWT-bearer.
func (s *Sender) signJWT(claims jwtClaims) (string, error) {
	header, err := json.Marshal(jwtHeader{Alg: "RS256", Typ: "JWT"})
	if err != nil {
		return "", fmt.Errorf("susun header JWT: %w", err)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("susun klaim JWT: %w", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." +
		base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("tandatangani JWT: %w", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// parsePrivateKey mengurai kunci privat service account dari PEM (PKCS#1 atau
// PKCS#8).
func parsePrivateKey(pemKey string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		return nil, fmt.Errorf("kunci privat FCM bukan PEM yang valid")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("urai kunci privat FCM: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("kunci privat FCM bukan RSA")
	}
	return key, nil
}
