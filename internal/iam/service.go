package iam

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gatedock/gatedock/internal/store"
	"golang.org/x/crypto/bcrypt"
)

// Service provides IAM operations on top of a Store and PolicySnapshot.
type Service struct {
	Store  store.Store
	Engine *Engine
}

// EffectiveGrant is a grant with inheritance provenance.
type EffectiveGrant struct {
	AppID         string `json:"app_id"`
	Category      string `json:"category"`
	Path          string `json:"path"`
	Inherited     bool   `json:"inherited"`
	InheritedFrom string `json:"inherited_from,omitempty"`
	SourceType    string `json:"source_type"` // direct | group | role
	SourceID      string `json:"source_id"`
	SourceName    string `json:"source_name"`
	GrantID       string `json:"grant_id,omitempty"`
}

// CheckResult is the IAM API check response.
type CheckResult struct {
	Allowed bool `json:"allowed"`
}

// NewID returns a random 128-bit hex id.
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

const (
	PrefixUser           = "usr"
	PrefixGroup          = "grp"
	PrefixRole           = "rol"
	PrefixServiceAccount = "sa"
	PrefixGrant          = "grt"
	PrefixEdge           = "edg"
	PrefixToken          = "tok"
	PrefixIdentity       = "uid"
)

// NewPrefixedID returns prefix_ plus a full 128-bit NewID().
func NewPrefixedID(prefix string) string {
	return prefix + "_" + NewID()
}

func NewUserID() string           { return NewPrefixedID(PrefixUser) }
func NewGroupID() string          { return NewPrefixedID(PrefixGroup) }
func NewRoleID() string           { return NewPrefixedID(PrefixRole) }
func NewServiceAccountID() string { return NewPrefixedID(PrefixServiceAccount) }
func NewGrantID() string          { return NewPrefixedID(PrefixGrant) }
func NewEdgeID() string           { return NewPrefixedID(PrefixEdge) }
func NewTokenID() string          { return NewPrefixedID(PrefixToken) }
func NewIdentityID() string       { return NewPrefixedID(PrefixIdentity) }

// HashPassword hashes a local-user password.
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword verifies a local-user password.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// MintToken creates a raw gd_… token and returns (raw, hash, prefix).
func MintToken() (raw, hash, prefix string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", "", err
	}
	raw = "gd_" + base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	prefix = raw[:10]
	return raw, hash, prefix, nil
}

// HashToken hashes a raw bearer token for lookup.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *Service) snapshot(ctx context.Context) *PolicySnapshot {
	if s.Engine != nil {
		if snap := s.Engine.Snapshot(); snap != nil {
			return snap
		}
	}
	if s.Store == nil {
		return nil
	}
	eng := NewEngine(s.Store, 0)
	if err := eng.Reload(ctx); err != nil {
		return nil
	}
	return eng.Snapshot()
}

// ReloadSnapshot rebuilds the in-memory policy view after a local write.
func (s *Service) ReloadSnapshot(ctx context.Context) {
	if s.Engine != nil {
		_ = s.Engine.Reload(ctx)
	}
}

// EffectiveGrants computes a user's effective grants with inheritance metadata.
func (s *Service) EffectiveGrants(ctx context.Context, userID string) ([]EffectiveGrant, error) {
	if snap := s.snapshot(ctx); snap != nil {
		return snap.EffectiveGrants(userID), nil
	}
	return nil, store.ErrNotFound
}

// ServiceEffectiveGrants computes grants for a service account.
func (s *Service) ServiceEffectiveGrants(ctx context.Context, serviceID string) ([]EffectiveGrant, error) {
	return s.EffectiveGrants(ctx, serviceID)
}

// Check reports whether a principal may access a permission.
// The last arguments may be a single resolved path, or a legacy (app, category, path) triple.
func (s *Service) Check(ctx context.Context, principalType, principalID, app, category, path string) (bool, error) {
	_ = principalType
	need := path
	if category != "" || (app != "" && !strings.HasPrefix(path, "/")) {
		need = ComposePath(app, category, path)
	} else if app != "" && category == "" && !strings.HasPrefix(path, "/Routes/") && path != "/*" {
		need = ComposePath(app, "Routes", path)
	}
	if snap := s.snapshot(ctx); snap != nil {
		return snap.Allows(principalID, need), nil
	}
	return false, store.ErrNotFound
}

// CheckPath reports whether principalID may access a resolved path.
func (s *Service) CheckPath(ctx context.Context, principalID, path string) bool {
	if snap := s.snapshot(ctx); snap != nil {
		return snap.Allows(principalID, path)
	}
	return false
}

// Explain returns the permission simulator result.
func (s *Service) Explain(ctx context.Context, principalID, path string) ExplainResult {
	if snap := s.snapshot(ctx); snap != nil {
		return snap.Explain(principalID, path)
	}
	return ExplainResult{PrincipalID: principalID, Path: path}
}

// IntersectScopes returns owner's grants filtered by token scopes (intersection).
// Empty scopes mean unscoped (full owner grants).
func IntersectScopes(owner []EffectiveGrant, scopes []store.TokenScope) []EffectiveGrant {
	if len(scopes) == 0 {
		return owner
	}
	var paths []string
	for _, sc := range scopes {
		p := sc.Path
		if sc.AppID != "" || sc.Category != "" {
			p = ComposePath(sc.AppID, sc.Category, sc.Path)
		}
		if p != "" {
			paths = append(paths, p)
		}
	}
	var out []EffectiveGrant
	for _, g := range owner {
		if ScopesAllow(paths, g.Path) || scopeCoversGrant(paths, g.Path) {
			out = append(out, g)
		}
	}
	return out
}

func scopeCoversGrant(scopes []string, grantPath string) bool {
	for _, sc := range scopes {
		if MatchPath(sc, grantPath) || MatchPath(grantPath, sc) {
			return true
		}
	}
	return false
}

// FilterGrantsByCategory returns grants matching app/category.
func FilterGrantsByCategory(grants []EffectiveGrant, app, category string) []EffectiveGrant {
	var out []EffectiveGrant
	for _, g := range grants {
		if app != "" && g.AppID != app && g.AppID != "*" && g.Path != "/*" {
			continue
		}
		if category != "" && g.Category != category && g.Category != "*" {
			continue
		}
		out = append(out, g)
	}
	return out
}

// WhoHasPermission finds principals with a matching grant.
func (s *Service) WhoHasPermission(ctx context.Context, app, category, path string) ([]map[string]any, error) {
	need := path
	if category != "" || app != "" {
		need = ComposePath(app, category, path)
	}
	users, err := s.Store.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	var results []map[string]any
	for _, u := range users {
		if u.Disabled {
			continue
		}
		grants, err := s.EffectiveGrants(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		for _, g := range grants {
			if MatchPath(g.Path, need) {
				results = append(results, map[string]any{
					"principal_type": "user",
					"principal_id":   u.ID,
					"username":       u.Username,
					"display_name":   u.DisplayName,
					"via":            g.SourceName,
					"grant_path":     g.Path,
				})
				break
			}
		}
	}
	return results, nil
}

// ParseScopesJSON parses token scopes from either a string array or legacy objects.
func ParseScopesJSON(s string) ([]store.TokenScope, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" {
		return nil, nil
	}
	var paths []string
	if err := json.Unmarshal([]byte(s), &paths); err == nil {
		out := make([]store.TokenScope, 0, len(paths))
		for _, p := range paths {
			out = append(out, store.TokenScope{Path: p})
		}
		return out, nil
	}
	var scopes []store.TokenScope
	if err := json.Unmarshal([]byte(s), &scopes); err != nil {
		return nil, err
	}
	for i := range scopes {
		if scopes[i].AppID != "" || scopes[i].Category != "" {
			scopes[i].Path = ComposePath(scopes[i].AppID, scopes[i].Category, scopes[i].Path)
		}
	}
	return scopes, nil
}

// ScopePaths returns resolved path strings from parsed scopes.
func ScopePaths(scopes []store.TokenScope) []string {
	var out []string
	for _, sc := range scopes {
		p := sc.Path
		if sc.AppID != "" || sc.Category != "" {
			p = ComposePath(sc.AppID, sc.Category, sc.Path)
		}
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SeedAdmin creates a local admin user with full Routes access to core apps.
func (s *Service) SeedAdmin(ctx context.Context, username, password string) (*store.User, error) {
	existing, err := s.Store.GetUserByUsername(ctx, username)
	if err == nil {
		s.ReloadSnapshot(ctx)
		return existing, nil
	}
	if err != store.ErrNotFound {
		return nil, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &store.User{
		ID: NewUserID(), Username: username, Email: username + "@localhost",
		DisplayName: "Administrator", PasswordHash: hash, IsLocal: true,
	}
	if err := s.Store.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	role := &store.Role{ID: NewRoleID(), Name: "GateDock_Admin", Label: "GateDock Administrator", Description: "Full access"}
	if err := s.Store.CreateRole(ctx, role); err != nil {
		return nil, err
	}
	if err := s.Store.AssignRole(ctx, store.PrincipalUser, u.ID, role.ID); err != nil {
		return nil, err
	}
	for _, path := range []string{"/Routes/iam/*", "/Routes/inventory/*", "/Routes/audit/*", "/Routes/apidocs/*", "/Routes/*", "/*"} {
		g := &store.Grant{ID: NewGrantID(), PrincipalID: role.ID, Path: path}
		if err := s.Store.CreateGrant(ctx, g); err != nil {
			return nil, err
		}
	}
	s.ReloadSnapshot(ctx)
	return u, nil
}

// HasRouteAccess checks Routes grants for an app path.
func (s *Service) HasRouteAccess(ctx context.Context, grants []EffectiveGrant, appID, routePath string) bool {
	need := RoutePermissionPath(appID, routePath)
	for _, g := range grants {
		if MatchPath(g.Path, need) {
			return true
		}
	}
	return false
}

// BootstrapFirstAdmin creates admin if no users exist.
func (s *Service) BootstrapFirstAdmin(ctx context.Context) (*store.User, string, error) {
	users, err := s.Store.ListUsers(ctx)
	if err != nil {
		return nil, "", err
	}
	if len(users) > 0 {
		return nil, "", nil
	}
	pwBytes := make([]byte, 12)
	_, _ = rand.Read(pwBytes)
	password := base64.RawURLEncoding.EncodeToString(pwBytes)
	u, err := s.SeedAdmin(ctx, "admin", password)
	return u, password, err
}

// NormalizeOwnerType maps legacy service owner types.
func NormalizeOwnerType(t string) string {
	if t == "service" || t == store.PrincipalService {
		return store.PrincipalService
	}
	if t == "" {
		return store.PrincipalUser
	}
	return t
}

// MustPath validates a resolved path or returns an error.
func MustPath(path string) error {
	return ValidateResolvedPath(path)
}

var _ = fmt.Sprintf
