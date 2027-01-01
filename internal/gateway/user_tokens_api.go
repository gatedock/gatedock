package gateway

import (
	"net/http"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// handleAdminUserTokens manages another user's personal access tokens.
// Routes live under /apps/iam/api/users/{id}/tokens. Service account and app
// tokens are not reachable here.
func (s *Server) handleAdminUserTokens(w http.ResponseWriter, r *http.Request, userID string, rest []string) {
	user, err := s.Store.GetUser(r.Context(), userID)
	if err != nil || user == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	if len(rest) == 0 {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !s.requireUserTokenPerm(w, r, iam.PermUsersTokensView) {
			return
		}
		tokens, err := s.Store.ListTokens(r.Context(), store.TokenFilter{
			OwnerType: store.PrincipalUser, OwnerID: user.ID, IncludeRevoked: true,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.auditIAM(r, "token.list", "listed tokens for "+userAuditRef(user), map[string]string{
			"target_user_id": user.ID, "target_username": user.Username,
		})
		writeJSON(w, s.tokenListJSON(tokens, s.tokenOwnerNames(r)))
		return
	}

	if len(rest) == 1 && rest[0] == "scope-options" {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !s.requireUserTokenPerm(w, r, iam.PermUsersTokensEditScopes) {
			return
		}
		paths, effective := s.scopeOptionsForOwner(r, user.ID)
		writeJSON(w, map[string]any{"permissions": paths, "effective": effective})
		return
	}

	tokenID := rest[0]
	tok, err := s.Store.GetToken(r.Context(), tokenID)
	if err != nil || tok == nil || !tokenOwnedByUser(tok, user.ID) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	if len(rest) == 2 && rest[1] == "revoke" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !s.requireUserTokenPerm(w, r, iam.PermUsersTokensRevoke) {
			return
		}
		s.revokeUserToken(w, r, tok, user)
		return
	}
	if len(rest) != 1 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodPatch:
		if !s.requireUserTokenPerm(w, r, iam.PermUsersTokensEditScopes) {
			return
		}
		s.updateUserTokenScopes(w, r, tok, user)
	case http.MethodDelete:
		if !s.requireUserTokenPerm(w, r, iam.PermUsersTokensDelete) {
			return
		}
		s.deleteUserToken(w, r, tok, user)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) requireUserTokenPerm(w http.ResponseWriter, r *http.Request, perm string) bool {
	id := auth.FromContext(r.Context())
	if id == nil {
		s.denyTokenIAM(w, r, "unauthenticated user token admin")
		return false
	}
	if s.iamAllows(id, perm) {
		return true
	}
	s.denyTokenIAM(w, r, "missing "+perm)
	return false
}

func (s *Server) revokeUserToken(w http.ResponseWriter, r *http.Request, tok *store.APIToken, user *store.User) {
	if tok.RevokedAt != nil {
		writeJSON(w, map[string]string{"status": "revoked"})
		return
	}
	if err := s.Store.RevokeToken(r.Context(), tok.ID); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.Sessions.InvalidateToken(tok.ID)
	s.reloadPolicy(r.Context())
	s.auditIAM(r, "token.revoke", "revoked "+quotedAuditRef("token", tok.Name, tok.ID)+" for "+userAuditRef(user), s.tokenAuditDetail(r, tok, user))
	writeJSON(w, map[string]string{"status": "revoked"})
}

func (s *Server) deleteUserToken(w http.ResponseWriter, r *http.Request, tok *store.APIToken, user *store.User) {
	if err := s.Store.DeleteToken(r.Context(), tok.ID); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.Sessions.InvalidateToken(tok.ID)
	s.reloadPolicy(r.Context())
	s.auditIAM(r, "token.delete", "deleted "+quotedAuditRef("token", tok.Name, tok.ID)+" for "+userAuditRef(user), s.tokenAuditDetail(r, tok, user))
	writeJSON(w, map[string]string{"status": "deleted"})
}

func (s *Server) updateUserTokenScopes(w http.ResponseWriter, r *http.Request, tok *store.APIToken, user *store.User) {
	s.updateOwnedTokenScopesFor(w, r, tok, user)
}
