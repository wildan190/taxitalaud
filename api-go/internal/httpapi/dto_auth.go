package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/auth"
)

// ---------------------------------------------------------------------------
// Autentikasi
// ---------------------------------------------------------------------------

type tokenPairDTO struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenType        string    `json:"token_type"`
	ExpiresIn        int       `json:"expires_in"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type authSessionDTO struct {
	User         domain.AuthUser `json:"user"`
	Tokens       tokenPairDTO    `json:"tokens"`
	DriverStatus *string         `json:"driver_status,omitempty"`
}

type meResponse struct {
	User   domain.AuthUser   `json:"user"`
	Email  string            `json:"email,omitempty"`
	Phone  string            `json:"phone,omitempty"`
	Status domain.UserStatus `json:"status"`
	Driver *driverDTO        `json:"driver,omitempty"`
}

func toAuthSession(session auth.Session, accessTTL time.Duration) authSessionDTO {
	dto := authSessionDTO{
		User: session.User,
		Tokens: tokenPairDTO{
			AccessToken:      session.Tokens.AccessToken,
			RefreshToken:     session.Tokens.RefreshToken,
			TokenType:        "Bearer",
			ExpiresIn:        int(accessTTL.Seconds()),
			ExpiresAt:        session.Tokens.AccessExpiresAt,
			RefreshExpiresAt: session.Tokens.RefreshExpiresAt,
		},
	}
	if session.DriverStatus != nil {
		status := string(*session.DriverStatus)
		dto.DriverStatus = &status
	}
	return dto
}
