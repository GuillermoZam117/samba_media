package httpapi

import (
	"context"
	"net/http"
	"time"
)

type healthResponse struct {
	Status  string    `json:"status"`
	Service string    `json:"service,omitempty"`
	Version string    `json:"version,omitempty"`
	Time    time.Time `json:"time"`
}

type readyResponse struct {
	Status   string    `json:"status"`
	Database string    `json:"database"`
	Role     string    `json:"role,omitempty"`
	Time     time.Time `json:"time"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: "samba-media-api",
		Version: s.version,
		Time:    s.now().UTC(),
	})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.logger.Warn("readiness ping failed", "request_id", requestIDFrom(r), "error", err)
		writeJSON(w, http.StatusServiceUnavailable, readyResponse{
			Status:   "not_ready",
			Database: "error",
			Time:     s.now().UTC(),
		})
		return
	}
	role, err := s.store.CurrentUser(ctx)
	if err != nil {
		s.logger.Warn("readiness current_user failed", "request_id", requestIDFrom(r), "error", err)
		writeJSON(w, http.StatusServiceUnavailable, readyResponse{
			Status:   "not_ready",
			Database: "error",
			Time:     s.now().UTC(),
		})
		return
	}
	writeJSON(w, http.StatusOK, readyResponse{
		Status:   "ready",
		Database: "ok",
		Role:     role,
		Time:     s.now().UTC(),
	})
}
