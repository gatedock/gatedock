package gateway

import (
	"errors"
	"net/http"

	"github.com/gatedock/gatedock/internal/assertion"
	"github.com/gatedock/gatedock/internal/iam"
)

func (s *Server) handleAssertionKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireIAM(w, r, iam.PermSigningKeysManage) {
		return
	}
	if s.Signer == nil {
		http.Error(w, `{"error":"signer unavailable"}`, http.StatusInternalServerError)
		return
	}
	_ = s.Signer.Tick(r.Context())
	writeJSON(w, s.Signer.Status())
}

func (s *Server) handleAssertionKeyRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireIAM(w, r, iam.PermSigningKeysManage) {
		return
	}
	if s.Signer == nil {
		http.Error(w, `{"error":"signer unavailable"}`, http.StatusInternalServerError)
		return
	}
	if err := s.Signer.EmergencyRotate(r.Context()); err != nil {
		if errors.Is(err, assertion.ErrPinned) {
			http.Error(w, `{"error":"assertion key is pinned by operator configuration; automatic rotation is disabled"}`, http.StatusConflict)
			return
		}
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusInternalServerError)
		return
	}
	s.auditIAM(r, "assertion.rotate", "emergency rotated Gateway assertion signing key to "+s.Signer.Kid(), map[string]any{
		"reason":      "emergency",
		"current_kid": s.Signer.Kid(),
	})
	writeJSON(w, s.Signer.Status())
}
