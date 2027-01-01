package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// adminAudit mengembalikan riwayat catatan audit.
func (s *server) adminAudit(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 200)
	offset := queryInt(r, "offset", 0, 0)

	entries, total, err := s.deps.Admin.Audit(
		r.Context(), queryString(r, "entity"), queryString(r, "entity_id"), limit, offset,
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, auditListDTO{Items: toAuditDTOs(entries), Total: total})
}
