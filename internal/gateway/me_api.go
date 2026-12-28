package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// handleMeTokens lists, mints, and revokes the caller's own personal access tokens.
func (s *Server) handleMeTokens(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if id.CallerType == store.CallerService {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodGet:
		tokens, err := s.Store.ListTokens(r.Context(), store.TokenFilter{
			OwnerType: store.PrincipalUser, OwnerID: id.UserID,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, tokenListJSON(tokens))
	case http.MethodPost:
		var body struct {
			Name      string             `json:"name"`
			Scopes    []store.TokenScope `json:"scopes"`
			ExpiresIn int                `json:"expires_in_days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		raw, hash, prefix, err := iam.MintToken()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var scopesJSON string
		if len(body.Scopes) > 0 {
			paths := iam.ScopePaths(body.Scopes)
			for _, p := range paths {
				if err := iam.ValidateResolvedPath(p); err != nil {
					http.Error(w, `{"error":"invalid token scope path"}`, http.StatusBadRequest)
					return
				}
			}
			b, _ := json.Marshal(paths)
			scopesJSON = string(b)
		}
		tok := &store.APIToken{
			ID: iam.NewTokenID(), Name: body.Name, TokenHash: hash, Prefix: prefix,
			OwnerType: store.PrincipalUser, OwnerID: id.UserID, PrincipalID: id.UserID,
			ScopesJSON: scopesJSON, CreatedAt: time.Now().UTC(), CreatedBy: id.UserID,
		}
		if body.ExpiresIn > 0 {
			exp := time.Now().UTC().Add(time.Duration(body.ExpiresIn) * 24 * time.Hour)
			tok.ExpiresAt = &exp
		} else {
			exp := time.Now().UTC().Add(90 * 24 * time.Hour)
			tok.ExpiresAt = &exp
		}
		if err := s.Store.CreateToken(r.Context(), tok); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.reloadPolicy(r.Context())
		s.auditIAM(r, "token.create", "created token "+quotedAuditRef("token", tok.Name, tok.ID)+" for "+s.tokenOwnerAuditRef(r.Context(), tok), map[string]string{
			"token_id": tok.ID, "name": tok.Name, "owner_type": tok.OwnerType, "owner_id": tok.OwnerID,
		})
		writeJSON(w, map[string]any{
			"id": tok.ID, "name": tok.Name, "prefix": tok.Prefix, "token": raw,
			"expires_at": tok.ExpiresAt, "warning": "Store this token now; it will not be shown again.",
		})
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
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tid := strings.TrimPrefix(r.URL.Path, "/api/me/tokens/")
	tid = strings.Trim(tid, "/")
	if tid == "" {
		http.NotFound(w, r)
		return
	}
	tok, err := s.Store.GetToken(r.Context(), tid)
	if err != nil || tok == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if tok.OwnerID != id.UserID || (tok.OwnerType != "" && tok.OwnerType != store.PrincipalUser && tok.OwnerType != "user") {
		http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
		return
	}
	if err := s.Store.RevokeToken(r.Context(), tid); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.Sessions.InvalidateToken(tid)
	s.reloadPolicy(r.Context())
	s.auditIAM(r, "token.revoke", "revoked "+quotedAuditRef("token", tok.Name, tok.ID), map[string]string{
		"token_id": tok.ID, "name": tok.Name,
	})
	writeJSON(w, map[string]string{"status": "revoked"})
}

func tokenListJSON(tokens []store.APIToken) []map[string]any {
	out := make([]map[string]any, 0, len(tokens))
	for _, x := range tokens {
		out = append(out, map[string]any{
			"id": x.ID, "name": x.Name, "prefix": x.Prefix,
			"owner_type": x.OwnerType, "owner_id": x.OwnerID,
			"expires_at": x.ExpiresAt, "last_used_at": x.LastUsedAt, "created_at": x.CreatedAt,
		})
	}
	return out
}
