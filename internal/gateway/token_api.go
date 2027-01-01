package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

const (
	maxTokenNameLen        = 128
	maxTokenDescriptionLen = 512
)

type tokenCreateBody struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	OwnerType   string             `json:"owner_type"`
	OwnerID     string             `json:"owner_id"`
	Scopes      []store.TokenScope `json:"scopes"`
	ExpiresIn   *int               `json:"expires_in_days"`
}

func tokenListJSON(tokens []store.APIToken, ownerNames map[string]string) []map[string]any {
	out := make([]map[string]any, 0, len(tokens))
	for _, x := range tokens {
		scopes, _ := iam.ParseScopesJSON(x.ScopesJSON)
		ownerName := ownerNames[x.OwnerID]
		if ownerName == "" {
			ownerName = ownerNames[x.PrincipalID]
		}
		out = append(out, map[string]any{
			"id": x.ID, "name": x.Name, "description": x.Description, "prefix": x.Prefix,
			"owner_type": x.OwnerType, "owner_id": x.OwnerID, "owner_name": ownerName,
			"scopes":     iam.ScopePaths(scopes),
			"expires_at": x.ExpiresAt, "last_used_at": x.LastUsedAt, "created_at": x.CreatedAt,
			"revoked_at": x.RevokedAt,
		})
	}
	return out
}

func (s *Server) tokenOwnerNames(r *http.Request) map[string]string {
	names := map[string]string{}
	principals, err := s.Store.ListPrincipals(r.Context())
	if err != nil {
		return names
	}
	for _, p := range principals {
		name := strings.TrimSpace(p.DisplayName)
		if name == "" {
			name = p.Slug
		}
		names[p.ID] = name
	}
	return names
}

func (s *Server) denyTokenIAM(w http.ResponseWriter, r *http.Request, reason string) {
	s.auditIAMDenied(r, reason)
	http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
}

func (s *Server) requireTokenCreate(w http.ResponseWriter, r *http.Request, ownerType, ownerID string) bool {
	id := auth.FromContext(r.Context())
	if id == nil {
		s.denyTokenIAM(w, r, "unauthenticated token create")
		return false
	}
	ownerType = iam.NormalizeOwnerType(ownerType)
	self := ownerType == store.PrincipalUser && ownerID == id.UserID
	switch {
	case self:
		if s.iamAllows(id, iam.PermTokensCreateSelf) {
			return true
		}
		s.denyTokenIAM(w, r, "missing "+iam.PermTokensCreateSelf)
		return false
	case ownerType == store.PrincipalService:
		if s.iamAllows(id, iam.PermServiceAccountsManageTokens) {
			return true
		}
		s.denyTokenIAM(w, r, "missing "+iam.PermServiceAccountsManageTokens)
		return false
	default:
		if s.iamAllows(id, iam.PermTokensCreate) {
			return true
		}
		s.denyTokenIAM(w, r, "missing "+iam.PermTokensCreate)
		return false
	}
}

func (s *Server) canListPrincipalTokens(id *auth.Identity, ownerType, ownerID string) bool {
	if id == nil {
		return false
	}
	if s.iamAllows(id, iam.PermTokensRead) {
		return true
	}
	ownerType = iam.NormalizeOwnerType(ownerType)
	if ownerType == store.PrincipalService && ownerID != "" && s.iamAllows(id, iam.PermServiceAccountsManageTokens) {
		return true
	}
	if ownerType == store.PrincipalApp && ownerID != "" && s.iamAllows(id, iam.PermTokensCreate) {
		return true
	}
	return false
}

func validateTokenName(name string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "token name required"
	}
	if utf8.RuneCountInString(name) > maxTokenNameLen {
		return "", "token name is too long"
	}
	return name, ""
}

func validateTokenDescription(description string) (string, string) {
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > maxTokenDescriptionLen {
		return "", "token description is too long"
	}
	return description, ""
}

func (s *Server) ownerAllowsScope(ownerID, path string) bool {
	snap := s.snapshot()
	if snap == nil {
		return false
	}
	return snap.Allows(ownerID, path)
}

func (s *Server) mintOwnedToken(w http.ResponseWriter, r *http.Request, ownerType, ownerID string, body tokenCreateBody) {
	id := auth.FromContext(r.Context())
	name, errMsg := validateTokenName(body.Name)
	if errMsg != "" {
		http.Error(w, `{"error":"`+errMsg+`"}`, http.StatusBadRequest)
		return
	}
	description, errMsg := validateTokenDescription(body.Description)
	if errMsg != "" {
		http.Error(w, `{"error":"`+errMsg+`"}`, http.StatusBadRequest)
		return
	}
	ownerType = iam.NormalizeOwnerType(ownerType)
	if ownerID == "" {
		http.Error(w, `{"error":"owner_id required"}`, http.StatusBadRequest)
		return
	}
	if !s.principalExists(r, ownerType, ownerID) {
		http.Error(w, `{"error":"owner not found"}`, http.StatusNotFound)
		return
	}

	var scopesJSON string
	if ownerType == store.PrincipalService || ownerType == store.PrincipalApp {
		if len(iam.ScopePaths(body.Scopes)) > 0 {
			http.Error(w, `{"error":"service account and app tokens inherit principal permissions and do not accept scopes"}`, http.StatusBadRequest)
			return
		}
	} else if len(body.Scopes) > 0 {
		paths := iam.ScopePaths(body.Scopes)
		for _, p := range paths {
			if err := iam.ValidateResolvedPath(p); err != nil {
				http.Error(w, `{"error":"invalid token scope path"}`, http.StatusBadRequest)
				return
			}
			if !s.ownerAllowsScope(ownerID, p) {
				s.denyTokenIAM(w, r, "token scope exceeds owner permissions:"+p)
				return
			}
		}
		b, _ := json.Marshal(paths)
		scopesJSON = string(b)
	}

	raw, hash, prefix, err := iam.MintToken()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tok := &store.APIToken{
		ID: iam.NewTokenID(), Name: name, Description: description, TokenHash: hash, Prefix: prefix,
		OwnerType: ownerType, OwnerID: ownerID, PrincipalID: ownerID,
		ScopesJSON: scopesJSON, CreatedAt: time.Now().UTC(), CreatedBy: id.UserID,
	}
	if body.ExpiresIn != nil {
		if *body.ExpiresIn < 1 {
			http.Error(w, `{"error":"expires_in_days must be at least 1, or null for never"}`, http.StatusBadRequest)
			return
		}
		exp := time.Now().UTC().Add(time.Duration(*body.ExpiresIn) * 24 * time.Hour)
		tok.ExpiresAt = &exp
	}
	if err := s.Store.CreateToken(r.Context(), tok); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.reloadPolicy(r.Context())
	expiresAudit := "never"
	if tok.ExpiresAt != nil {
		expiresAudit = tok.ExpiresAt.UTC().Format(time.RFC3339)
	}
	s.auditIAM(r, "token.create", "created token "+quotedAuditRef("token", tok.Name, tok.ID)+" for "+s.tokenOwnerAuditRef(r.Context(), tok), map[string]string{
		"token_id": tok.ID, "name": tok.Name, "owner_type": tok.OwnerType, "owner_id": tok.OwnerID, "expires_at": expiresAudit,
	})
	writeJSON(w, map[string]any{
		"id": tok.ID, "name": tok.Name, "description": tok.Description, "prefix": tok.Prefix, "token": raw,
		"expires_at": tok.ExpiresAt, "warning": "Store this token now; it will not be shown again.",
	})
}

func (s *Server) principalExists(r *http.Request, ownerType, ownerID string) bool {
	switch iam.NormalizeOwnerType(ownerType) {
	case store.PrincipalUser:
		_, err := s.Store.GetUser(r.Context(), ownerID)
		return err == nil
	case store.PrincipalService:
		_, err := s.Store.GetServiceAccount(r.Context(), ownerID)
		return err == nil
	case store.PrincipalApp:
		_, err := s.Store.GetDockedApp(r.Context(), ownerID)
		return err == nil
	default:
		return false
	}
}

func (s *Server) revokeOwnedToken(w http.ResponseWriter, r *http.Request, tok *store.APIToken) {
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
	s.auditIAM(r, "token.revoke", "revoked "+quotedAuditRef("token", tok.Name, tok.ID), map[string]string{
		"token_id": tok.ID, "name": tok.Name,
	})
	writeJSON(w, map[string]string{"status": "revoked"})
}

func (s *Server) deleteOwnedToken(w http.ResponseWriter, r *http.Request, tok *store.APIToken) {
	if err := s.Store.DeleteToken(r.Context(), tok.ID); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.Sessions.InvalidateToken(tok.ID)
	s.reloadPolicy(r.Context())
	s.auditIAM(r, "token.delete", "deleted "+quotedAuditRef("token", tok.Name, tok.ID), map[string]string{
		"token_id": tok.ID, "name": tok.Name,
	})
	writeJSON(w, map[string]string{"status": "deleted"})
}

func tokenOwnedByUser(tok *store.APIToken, userID string) bool {
	if tok == nil {
		return false
	}
	if tok.OwnerID != userID {
		return false
	}
	return tok.OwnerType == "" || tok.OwnerType == store.PrincipalUser || tok.OwnerType == "user"
}
