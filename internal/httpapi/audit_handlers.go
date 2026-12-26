package httpapi

import (
	"errors"
	"net/http"

	"github.com/sambamedia/samba-media/internal/auth"
	"github.com/sambamedia/samba-media/internal/store"
)

type commandAuditList struct {
	Events []store.AuditLogEntry `json:"events"`
}

// handleCommandAudit returns the audit trail for a command the caller can see.
func (s *Server) handleCommandAudit(w http.ResponseWriter, r *http.Request) {
	id, scope, ok := s.requireClientPermission(w, r, auth.PermCommandsRead)
	if !ok {
		return
	}
	commandID, ok := parsePathUUID(w, r, "commandId")
	if !ok {
		return
	}
	cmd, err := s.store.GetCommand(r.Context(), id.TenantContext(), commandID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.writeNotFoundOrCrossTenant(w, r, id, "command", commandID, auth.PermCommandsRead)
			return
		}
		s.logger.Error("get command for audit failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	_, visible, err := s.filterCommandForScope(r, id, scope, cmd)
	if err != nil {
		s.logger.Error("filter command scope for audit failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	if !visible {
		s.auditDenied(r, id, auth.PermCommandsRead, "command", commandID.String())
		writeError(w, r, http.StatusForbidden, "forbidden", "command is outside your scope", nil)
		return
	}
	events, err := s.store.ListCommandAudit(r.Context(), id.TenantContext(), commandID)
	if err != nil {
		s.logger.Error("list command audit failed", "request_id", requestIDFrom(r), "error", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	writeJSON(w, http.StatusOK, commandAuditList{Events: events})
}
