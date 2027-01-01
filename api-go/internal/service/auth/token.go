// Package auth menangani autentikasi akun multi-peran Taxi Talaud:
// login kata sandi, OTP telepon, refresh token, switch peran, dan logout.
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Jenis token yang dibedakan pada klaim agar refresh token tidak dapat dipakai
// sebagai access token dan sebaliknya.
const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

// Claims adalah klaim JWT Taxi Talaud.
type Claims struct {
	FullName   string   `json:"full_name"`
	Roles      []string `json:"roles"`
	ActiveRole string   `json:"active_role"`
	TokenType  string   `json:"typ"`
	jwt.RegisteredClaims
}

// TokenPair adalah pasangan token akses dan refresh beserta masa berlakunya.
type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	RefreshTokenID   string
}

// TokenManager menandatangani dan memverifikasi token HS256.
type TokenManager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
	clock      domain.Clock
}

// NewTokenManager membuat pengelola token baru.
func NewTokenManager(secret, issuer string, accessTTL, refreshTTL time.Duration, clock domain.Clock) *TokenManager {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	return &TokenManager{
		secret:     []byte(secret),
		issuer:     issuer,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		clock:      clock,
	}
}

// RefreshTTL mengembalikan masa berlaku refresh token.
func (m *TokenManager) RefreshTTL() time.Duration { return m.refreshTTL }

// Issue membuat pasangan token untuk sebuah akun.
func (m *TokenManager) Issue(user domain.AuthUser) (TokenPair, error) {
	now := m.clock.Now()

	access, accessExp, err := m.sign(user, tokenTypeAccess, uuid.NewString(), now, m.accessTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refreshID := uuid.NewString()
	refresh, refreshExp, err := m.sign(user, tokenTypeRefresh, refreshID, now, m.refreshTTL)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:      access,
		RefreshToken:     refresh,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		RefreshTokenID:   refreshID,
	}, nil
}

func (m *TokenManager) sign(user domain.AuthUser, typ, tokenID string, now time.Time, ttl time.Duration) (string, time.Time, error) {
	expiresAt := now.Add(ttl)
	claims := Claims{
		FullName:   user.FullName,
		Roles:      domain.RolesToStrings(user.Roles),
		ActiveRole: string(user.ActiveRole),
		TokenType:  typ,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   user.ID,
			ID:        tokenID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("tanda tangani token: %w", err)
	}
	return signed, expiresAt, nil
}

// Verify memverifikasi access token dan mengembalikan identitas pemiliknya.
// Method ini memenuhi middleware.TokenVerifier.
func (m *TokenManager) Verify(accessToken string) (domain.AuthUser, error) {
	claims, err := m.parse(accessToken, tokenTypeAccess)
	if err != nil {
		return domain.AuthUser{}, err
	}
	return domain.AuthUser{
		ID:         claims.Subject,
		FullName:   claims.FullName,
		Roles:      domain.RolesFromStrings(claims.Roles),
		ActiveRole: domain.Role(claims.ActiveRole),
	}, nil
}

// ParseRefresh memverifikasi refresh token dan mengembalikan ID token beserta pemiliknya.
func (m *TokenManager) ParseRefresh(refreshToken string) (tokenID, userID string, err error) {
	claims, err := m.parse(refreshToken, tokenTypeRefresh)
	if err != nil {
		return "", "", err
	}
	return claims.ID, claims.Subject, nil
}

func (m *TokenManager) parse(raw, expectedType string) (*Claims, error) {
	if raw == "" {
		return nil, domain.ErrUnauthorized("token tidak boleh kosong")
	}
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("algoritma tanda tangan tidak didukung")
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired())
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domain.ErrUnauthorized("token sudah kedaluwarsa")
		}
		return nil, domain.ErrUnauthorized("token tidak valid")
	}
	if claims.TokenType != expectedType {
		return nil, domain.ErrUnauthorized("jenis token tidak sesuai")
	}
	if claims.Subject == "" {
		return nil, domain.ErrUnauthorized("token tidak memuat identitas akun")
	}
	return claims, nil
}
