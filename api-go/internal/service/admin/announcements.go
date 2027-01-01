package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Announcements mengambil daftar pengumuman.
func (s *Service) Announcements(ctx context.Context, activeOnly bool, limit int) ([]domain.Announcement, error) {
	return s.announcements.List(ctx, "", activeOnly, limit)
}

// CreateAnnouncement membuat pengumuman baru dan menyiarkannya ke klien.
func (s *Service) CreateAnnouncement(ctx context.Context, actor Actor, in AnnouncementInput) (*domain.Announcement, error) {
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	if title == "" || body == "" {
		return nil, domain.ErrValidation("judul dan isi pengumuman wajib diisi")
	}
	audience := strings.ToUpper(strings.TrimSpace(in.Audience))
	if audience == "" {
		audience = "ALL"
	}
	if !validAudience(audience) {
		return nil, domain.ErrValidation("audiensi harus ALL, PASSENGER, atau DRIVER")
	}
	severity := strings.ToUpper(strings.TrimSpace(in.Severity))
	if severity == "" {
		severity = "INFO"
	}
	if !validSeverity(severity) {
		return nil, domain.ErrValidation("tingkat pengumuman harus INFO, WARNING, atau CRITICAL")
	}

	announcement := &domain.Announcement{
		ID:        uuid.NewString(),
		Title:     title,
		Body:      body,
		Audience:  audience,
		Severity:  severity,
		Active:    true,
		CreatedBy: actor.ID,
	}
	if err := s.announcements.Create(ctx, announcement); err != nil {
		return nil, err
	}

	s.record(ctx, actor, "announcement.create", "announcement", announcement.ID, nil, map[string]any{
		"title": title, "audience": audience, "severity": severity,
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAnnouncement, Data: announcement,
	})
	return announcement, nil
}

func validAudience(audience string) bool {
	switch audience {
	case "ALL", "PASSENGER", "DRIVER":
		return true
	default:
		return false
	}
}

func validSeverity(severity string) bool {
	switch severity {
	case "INFO", "WARNING", "CRITICAL":
		return true
	default:
		return false
	}
}
