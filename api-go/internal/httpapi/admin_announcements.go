package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

// adminAnnouncements mengembalikan seluruh pengumuman.
func (s *server) adminAnnouncements(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 100)
	items, err := s.deps.Admin.Announcements(r.Context(), false, limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, announcementListDTO{Items: toAnnouncementDTOs(items)})
}

type adminAnnouncementBody struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Audience string `json:"audience"`
	Severity string `json:"severity"`
}

// adminCreateAnnouncement membuat pengumuman operasional baru.
func (s *server) adminCreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	var body adminAnnouncementBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	announcement, err := s.deps.Admin.CreateAnnouncement(r.Context(), adminActor(r), admin.AnnouncementInput{
		Title:    body.Title,
		Body:     body.Body,
		Audience: body.Audience,
		Severity: body.Severity,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toAnnouncementDTO(*announcement))
}
