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

func (s *Server) tokenScopeCoverage(ownerID, scopesJSON string) []map[string]any {
	scopes, _ := iam.ParseScopesJSON(scopesJSON)
	paths := iam.ScopePaths(scopes)
	out := make([]map[string]any, 0, len(paths))
	for _, path := range paths {
		out = append(out, map[string]any{
			"path":    path,
			"covered": s.ownerAllowsScope(ownerID, path),
		})
	}
	return out
}

func (s *Server) tokenListJSON(tokens []store.APIToken, ownerNames map[string]string) []map[string]any {
	out := make([]map[string]any, 0, len(tokens))
	for _, x := range tokens {
		ownerID := x.OwnerID
		if ownerID == "" {
			ownerID = x.PrincipalID
		}
		ownerName := ownerNames[x.OwnerID]
		if ownerName == "" {
			ownerName = ownerNames[x.PrincipalID]
		}
		out = append(out, map[string]any{
			"id": x.ID, "name": x.Name, "description": x.Description, "prefix": x.Prefix,
			"owner_type": x.OwnerType, "owner_id": x.OwnerID, "owner_name": ownerName,
			"scopes":            s.tokenScopeCoverage(ownerID, x.ScopesJSON),
			"scopes_updated_at": x.ScopesUpdatedAt,
			"expires_at":        x.ExpiresAt, "last_used_at": x.LastUsedAt, "created_at": x.CreatedAt,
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
	s.auditIAM(r, "token.revoke", "revoked "+quotedAuditRef("token", tok.Name, tok.ID), s.tokenAuditDetail(r, tok, nil))
	writeJSON(w, map[string]string{"status": "revoked"})
}

func (s *Server) deleteOwnedToken(w http.ResponseWriter, r *http.Request, tok *store.APIToken) {
	if err := s.Store.DeleteToken(r.Context(), tok.ID); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.Sessions.InvalidateToken(tok.ID)
	s.reloadPolicy(r.Context())
	s.auditIAM(r, "token.delete", "deleted "+quotedAuditRef("token", tok.Name, tok.ID), s.tokenAuditDetail(r, tok, nil))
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

type tokenScopesBody struct {
	Scopes []store.TokenScope `json:"scopes"`
}

func (s *Server) updateOwnedTokenScopes(w http.ResponseWriter, r *http.Request, tok *store.APIToken) {
	s.updateOwnedTokenScopesFor(w, r, tok, nil)
}

func (s *Server) updateOwnedTokenScopesFor(w http.ResponseWriter, r *http.Request, tok *store.APIToken, target *store.User) {
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if tok.OwnerType != "" && tok.OwnerType != store.PrincipalUser && tok.OwnerType != "user" {
		http.Error(w, `{"error":"service account and app tokens inherit principal permissions and do not accept scopes"}`, http.StatusBadRequest)
		return
	}
	if tok.RevokedAt != nil {
		http.Error(w, `{"error":"revoked tokens cannot change scopes"}`, http.StatusBadRequest)
		return
	}
	if tok.ExpiresAt != nil && !tok.ExpiresAt.After(time.Now().UTC()) {
		http.Error(w, `{"error":"expired tokens cannot change scopes"}`, http.StatusBadRequest)
		return
	}
	var body tokenScopesBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if body.Scopes == nil {
		http.Error(w, `{"error":"scopes required"}`, http.StatusBadRequest)
		return
	}
	paths := iam.ScopePaths(body.Scopes)
	oldScopes, _ := iam.ParseScopesJSON(tok.ScopesJSON)
	oldPaths := iam.ScopePaths(oldScopes)
	if oldPaths == nil {
		oldPaths = []string{}
	}
	already := map[string]bool{}
	for _, p := range oldPaths {
		already[p] = true
	}
	for _, p := range paths {
		if err := iam.ValidateResolvedPath(p); err != nil {
			http.Error(w, `{"error":"invalid token scope path"}`, http.StatusBadRequest)
			return
		}
		// Keep an already-present scope even if the owner no longer covers it.
		// Reject only a newly added scope the token owner's live grants do not cover.
		ownerID := tok.OwnerID
		if ownerID == "" {
			ownerID = tok.PrincipalID
		}
		if !already[p] && !s.ownerAllowsScope(ownerID, p) {
			s.denyTokenIAM(w, r, "token scope exceeds owner permissions:"+p)
			return
		}
	}
	if paths == nil {
		paths = []string{}
	}
	scopesJSON := ""
	if len(paths) > 0 {
		b, _ := json.Marshal(paths)
		scopesJSON = string(b)
	}
	updatedAt := time.Now().UTC()
	if err := s.Store.UpdateTokenScopes(r.Context(), tok.ID, scopesJSON, updatedAt); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.reloadPolicy(r.Context())
	oldJSON, _ := json.Marshal(oldPaths)
	newJSON, _ := json.Marshal(paths)
	detail := s.tokenAuditDetail(r, tok, target)
	detail["old_scopes"] = string(oldJSON)
	detail["new_scopes"] = string(newJSON)
	note := "updated scopes on " + quotedAuditRef("token", tok.Name, tok.ID)
	if target != nil {
		note += " for " + userAuditRef(target)
	}
	s.auditIAM(r, "token.scopes_update", note, detail)
	scopesJSONOut := ""
	if len(paths) > 0 {
		b, _ := json.Marshal(paths)
		scopesJSONOut = string(b)
	}
	writeJSON(w, map[string]any{
		"id": tok.ID, "name": tok.Name, "scopes": s.tokenScopeCoverage(tok.OwnerID, scopesJSONOut), "scopes_updated_at": updatedAt,
	})
}

func (s *Server) handleMeScopeOptions(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	if id.CallerType == store.CallerService {
		s.denyTokenIAM(w, r, "service callers cannot manage personal tokens")
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	paths, effective := s.scopeOptionsForOwner(r, id.UserID)
	writeJSON(w, map[string]any{"permissions": paths, "effective": effective})
}

func (s *Server) scopeOptionsForOwner(r *http.Request, ownerID string) ([]string, []string) {
	snap := s.snapshot()
	seen := map[string]bool{}
	var paths []string
	add := func(path string) {
		path = strings.TrimSpace(path)
		if path == "" || seen[path] {
			return
		}
		if snap == nil || !snap.Allows(ownerID, path) {
			return
		}
		seen[path] = true
		paths = append(paths, path)
	}
	for _, perm := range iam.AssignableCatalog(s.collectPermissionLeaves(r)) {
		add(perm.Path)
	}
	effective := []string{}
	if snap != nil {
		for _, g := range snap.EffectiveGrants(ownerID) {
			if g.Path == "" {
				continue
			}
			effective = append(effective, g.Path)
			add(g.Path)
		}
	}
	if paths == nil {
		paths = []string{}
	}
	return paths, effective
}

func (s *Server) tokenAuditDetail(r *http.Request, tok *store.APIToken, target *store.User) map[string]string {
	ownerType := tok.OwnerType
	if ownerType == "" {
		ownerType = store.PrincipalUser
	}
	ownerID := tok.OwnerID
	if ownerID == "" {
		ownerID = tok.PrincipalID
	}
	detail := map[string]string{
		"token_id":   tok.ID,
		"name":       tok.Name,
		"prefix":     tok.Prefix,
		"owner_type": ownerType,
		"owner_id":   ownerID,
	}
	if id := auth.FromContext(r.Context()); id != nil {
		detail["actor_user_id"] = id.UserID
		detail["actor_username"] = id.Username
	}
	if target != nil {
		detail["target_user_id"] = target.ID
		detail["target_username"] = target.Username
	}
	return detail
}
