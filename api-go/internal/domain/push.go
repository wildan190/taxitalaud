package domain

import (
	"context"
	"time"
)

// DeviceToken adalah token perangkat (FCM) yang didaftarkan aplikasi mobile
// agar server dapat mengirim notifikasi push milik satu pengguna.
type DeviceToken struct {
	Token     string
	UserID    string
	Platform  string
	UpdatedAt time.Time
}

// DeviceTokenRepository adalah port penyimpanan token perangkat.
type DeviceTokenRepository interface {
	Upsert(ctx context.Context, t *DeviceToken) error
	DeleteByToken(ctx context.Context, token string) error
	ListByUser(ctx context.Context, userID string) ([]DeviceToken, error)
	DeleteByTokens(ctx context.Context, tokens []string) error
}

// PushMessage adalah isi notifikasi push yang dikirim ke perangkat.
type PushMessage struct {
	Title string
	Body  string
	Data  map[string]string
}

// PushSender mengirim notifikasi push ke seluruh perangkat milik satu pengguna.
type PushSender interface {
	SendToUser(ctx context.Context, userID string, msg PushMessage) error
}
