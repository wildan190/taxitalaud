package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/middleware"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

// adminActor menyusun jejak audit admin dari konteks request.
func adminActor(r *http.Request) admin.Actor {
	user := authUser(r)
	return admin.Actor{
		ID:        user.ID,
		Role:      user.ActiveRole,
		IP:        middleware.ClientIP(r),
		UserAgent: r.UserAgent(),
	}
}

// adminStats mengembalikan KPI dashboard hari berjalan.
func (s *server) adminStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.deps.Admin.Stats(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, stats)
}
