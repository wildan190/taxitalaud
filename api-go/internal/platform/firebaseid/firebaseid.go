// Package firebaseid memverifikasi ID token Firebase Authentication di sisi
// server. Token yang diterbitkan Firebase SDK di aplikasi Android adalah JWT
// RS256 yang ditandatangani Google; verifier mencocokkan tanda tangannya dengan
// kunci publik securetoken Google, lalu memeriksa klaim `iss`, `aud`, dan
// kedaluwarsa sebelum mempercayai identitas pemiliknya.
package firebaseid

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// certURL adalah sumber kunci publik penanda tangan ID token Firebase.
const certURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

// Identity adalah data akun Firebase yang sudah terverifikasi.
type Identity struct {
	Subject       string
	Email         string
	Name          string
	EmailVerified bool
}

// Verifier memverifikasi ID token Firebase dan mengembalikan identitas pemiliknya.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (Identity, error)
}

// tokenVerifier memverifikasi ID token Firebase memakai kunci publik Google
// yang disimpan di cache agar tidak diunduh pada setiap permintaan.
type tokenVerifier struct {
	projectID string
	issuer    string
	certURL   string
	http      *http.Client

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	expiresAt time.Time
}

// New membuat verifier untuk proyek Firebase tertentu. client nil memakai klien
// bawaan dengan batas waktu 10 detik.
func New(projectID string, client *http.Client) Verifier {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	projectID = strings.TrimSpace(projectID)
	return &tokenVerifier{
		projectID: projectID,
		issuer:    "https://securetoken.google.com/" + projectID,
		certURL:   certURL,
		http:      client,
	}
}

// idClaims adalah subset klaim ID token Firebase yang dipakai.
type idClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	UserID        string `json:"user_id"`
	AuthTime      int64  `json:"auth_time"`
	jwt.RegisteredClaims
}

// Verify memvalidasi ID token Firebase dan mengembalikan identitas pemiliknya.
func (v *tokenVerifier) Verify(ctx context.Context, idToken string) (Identity, error) {
	if v.projectID == "" {
		return Identity{}, domain.ErrValidation("login Google belum dikonfigurasi pada server")
	}
	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return Identity{}, domain.ErrValidation("ID token wajib diisi")
	}

	claims := &idClaims{}
	_, err := jwt.ParseWithClaims(idToken, claims, v.keyFunc(ctx),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.projectID),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		// Kesalahan pengambilan kunci diteruskan apa adanya; sisanya berarti
		// token tidak sah.
		if domain.IsAPIError(err) {
			return Identity{}, domain.AsAPIError(err)
		}
		return Identity{}, domain.ErrUnauthorized("token Google tidak valid atau sudah kedaluwarsa")
	}

	subject := claims.UserID
	if subject == "" {
		subject = claims.Subject
	}
	if subject == "" {
		return Identity{}, domain.ErrUnauthorized("token tidak memuat identitas akun")
	}
	if claims.AuthTime > 0 && claims.AuthTime > time.Now().Add(time.Minute).Unix() {
		return Identity{}, domain.ErrUnauthorized("waktu autentikasi token tidak wajar")
	}

	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if email == "" {
		return Identity{}, domain.ErrValidation("akun Google tidak menyertakan email")
	}
	return Identity{
		Subject:       subject,
		Email:         email,
		Name:          strings.TrimSpace(claims.Name),
		EmailVerified: claims.EmailVerified,
	}, nil
}

// keyFunc mengembalikan kunci publik untuk `kid` token, dengan cache dan satu
// kali muat ulang bila kunci belum dikenal (mengakomodasi rotasi kunci Google).
func (v *tokenVerifier) keyFunc(ctx context.Context) jwt.Keyfunc {
	return func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			return nil, domain.ErrUnauthorized("token Google tanpa penanda kunci")
		}
		keys, err := v.publicKeys(ctx)
		if err != nil {
			return nil, err
		}
		if key, ok := keys[kid]; ok {
			return key, nil
		}
		keys, err = v.reload(ctx)
		if err != nil {
			return nil, err
		}
		if key, ok := keys[kid]; ok {
			return key, nil
		}
		return nil, domain.ErrUnauthorized("kunci publik token Google tidak dikenal")
	}
}

// publicKeys mengembalikan kunci publik dari cache bila masih berlaku.
func (v *tokenVerifier) publicKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	v.mu.RLock()
	keys, expiresAt := v.keys, v.expiresAt
	v.mu.RUnlock()
	if keys != nil && time.Now().Before(expiresAt) {
		return keys, nil
	}
	return v.reload(ctx)
}

// reload mengunduh dan mengurai kunci publik terbaru dari Google.
func (v *tokenVerifier) reload(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.certURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := v.http.Do(req)
	if err != nil {
		return nil, domain.ErrUnauthorized("gagal mengambil kunci publik Google")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, domain.ErrUnauthorized("kunci publik Google tidak tersedia")
	}

	var raw map[string]string
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&raw); err != nil {
		return nil, domain.ErrUnauthorized("respons kunci publik Google tidak dapat dibaca")
	}
	keys := make(map[string]*rsa.PublicKey, len(raw))
	for kid, certPEM := range raw {
		if pub, err := parseCert(certPEM); err == nil {
			keys[kid] = pub
		}
	}
	if len(keys) == 0 {
		return nil, domain.ErrUnauthorized("tidak ada kunci publik Google yang dapat dipakai")
	}

	v.mu.Lock()
	v.keys = keys
	v.expiresAt = time.Now().Add(cacheTTL(res.Header.Get("Cache-Control")))
	v.mu.Unlock()
	return keys, nil
}

// parseCert mengurai sertifikat X.509 berformat PEM menjadi kunci publik RSA.
func parseCert(certPEM string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil, fmt.Errorf("sertifikat tidak valid")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("kunci bukan RSA")
	}
	return pub, nil
}

// cacheTTL membaca max-age dari header Cache-Control; bawaan 1 jam bila kosong.
func cacheTTL(header string) time.Duration {
	const fallback = time.Hour
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(part, "max-age=") {
			continue
		}
		if secs, err := time.ParseDuration(strings.TrimPrefix(part, "max-age=") + "s"); err == nil && secs > 0 {
			return secs
		}
	}
	return fallback
}
