package gateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

// handleMeTokens lists and mints the caller's own personal access tokens.
func (s *Server) handleMeTokens(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if id.CallerType == store.CallerService {
		s.denyTokenIAM(w, r, "service callers cannot manage personal tokens")
		return
	}
	switch r.Method {
	case http.MethodGet:
		tokens, err := s.Store.ListTokens(r.Context(), store.TokenFilter{
			OwnerType: store.PrincipalUser, OwnerID: id.UserID, IncludeRevoked: true,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, s.tokenListJSON(tokens, s.tokenOwnerNames(r)))
	case http.MethodPost:
		if !s.requireTokenCreate(w, r, store.PrincipalUser, id.UserID) {
			return
		}
		var body tokenCreateBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		s.mintOwnedToken(w, r, store.PrincipalUser, id.UserID, body)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleMeToken(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if id.CallerType == store.CallerService {
		s.denyTokenIAM(w, r, "service callers cannot manage personal tokens")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/me/tokens/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	tid := parts[0]
	tok, err := s.Store.GetToken(r.Context(), tid)
	if err != nil || tok == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !tokenOwnedByUser(tok, id.UserID) {
		if r.Method == http.MethodPatch && len(parts) == 1 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		s.denyTokenIAM(w, r, "token is not owned by caller")
		return
	}
	if len(parts) == 2 && parts[1] == "revoke" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.revokeOwnedToken(w, r, tok)
		return
	}
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodPatch:
		s.updateOwnedTokenScopes(w, r, tok)
	case http.MethodDelete:
		s.deleteOwnedToken(w, r, tok)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
