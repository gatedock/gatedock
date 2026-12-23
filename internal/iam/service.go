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

// Service provides IAM operations on top of a Store.
type Service struct {
	Store store.Store
}

// EffectiveGrant is a grant with inheritance provenance.
type EffectiveGrant struct {
	AppID      string `json:"app_id"`
	Category   string `json:"category"`
	Path       string `json:"path"`
	Inherited  bool   `json:"inherited"`
	InheritedFrom string `json:"inherited_from,omitempty"`
	SourceType string `json:"source_type"` // direct | group | role
	SourceID   string `json:"source_id"`
	SourceName string `json:"source_name"`
	GrantID    string `json:"grant_id,omitempty"`
}

// CheckResult is the IAM API check response.
type CheckResult struct {
	Allowed bool `json:"allowed"`
}

// NewID returns a random URL-safe id.
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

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

// EffectiveGrants computes a user's effective grants with inheritance metadata.
func (s *Service) EffectiveGrants(ctx context.Context, userID string) ([]EffectiveGrant, error) {
	seen := map[string]*EffectiveGrant{}

	add := func(g store.Grant, inherited bool, sourceType, sourceID, sourceName string) {
		key := g.AppID + "|" + g.Category + "|" + g.Path
		if existing, ok := seen[key]; ok {
			// Prefer direct over inherited for display.
			if existing.Inherited && !inherited {
				existing.Inherited = false
				existing.InheritedFrom = ""
				existing.SourceType = sourceType
				existing.SourceID = sourceID
				existing.SourceName = sourceName
				existing.GrantID = g.ID
			}
			return
		}
		eg := &EffectiveGrant{
			AppID: g.AppID, Category: g.Category, Path: g.Path,
			Inherited: inherited, SourceType: sourceType, SourceID: sourceID, SourceName: sourceName, GrantID: g.ID,
		}
		if inherited {
			eg.InheritedFrom = sourceName
		}
		seen[key] = eg
	}

	user, err := s.Store.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	direct, err := s.Store.ListPrincipalGrants(ctx, store.PrincipalUser, userID)
	if err != nil {
		return nil, err
	}
	for _, g := range direct {
		add(g, false, "direct", userID, user.Username)
	}

	groups, err := s.Store.ListUserGroups(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, grp := range groups {
		gg, err := s.Store.ListPrincipalGrants(ctx, store.PrincipalGroup, grp.ID)
		if err != nil {
			return nil, err
		}
		for _, g := range gg {
			add(g, true, "group", grp.ID, "group:"+grp.Name)
		}
		roles, err := s.Store.ListPrincipalRoles(ctx, store.PrincipalGroup, grp.ID)
		if err != nil {
			return nil, err
		}
		for _, r := range roles {
			if err := s.collectRoleGrants(ctx, r, seen, add); err != nil {
				return nil, err
			}
		}
	}

	userRoles, err := s.Store.ListPrincipalRoles(ctx, store.PrincipalUser, userID)
	if err != nil {
		return nil, err
	}
	for _, r := range userRoles {
		if err := s.collectRoleGrants(ctx, r, seen, add); err != nil {
			return nil, err
		}
	}

	out := make([]EffectiveGrant, 0, len(seen))
	for _, eg := range seen {
		out = append(out, *eg)
	}
	return out, nil
}

func (s *Service) collectRoleGrants(ctx context.Context, r store.Role, seen map[string]*EffectiveGrant, add func(store.Grant, bool, string, string, string)) error {
	label := r.Label
	if label == "" {
		label = r.Name
	}
	sourceName := "role:" + label
	grants, err := s.Store.ListPrincipalGrants(ctx, store.PrincipalRole, r.ID)
	if err != nil {
		return err
	}
	for _, g := range grants {
		add(g, true, "role", r.ID, sourceName)
	}
	// Nested roles: roles assigned to this role.
	nested, err := s.Store.ListPrincipalRoles(ctx, store.PrincipalRole, r.ID)
	if err != nil {
		return err
	}
	for _, nr := range nested {
		if err := s.collectRoleGrants(ctx, nr, seen, add); err != nil {
			return err
		}
	}
	return nil
}

// ServiceEffectiveGrants computes grants for a service account.
func (s *Service) ServiceEffectiveGrants(ctx context.Context, serviceID string) ([]EffectiveGrant, error) {
	seen := map[string]*EffectiveGrant{}
	add := func(g store.Grant, inherited bool, sourceType, sourceID, sourceName string) {
		key := g.AppID + "|" + g.Category + "|" + g.Path
		if _, ok := seen[key]; ok {
			return
		}
		eg := &EffectiveGrant{
			AppID: g.AppID, Category: g.Category, Path: g.Path,
			Inherited: inherited, SourceType: sourceType, SourceID: sourceID, SourceName: sourceName, GrantID: g.ID,
		}
		if inherited {
			eg.InheritedFrom = sourceName
		}
		seen[key] = eg
	}
	sa, err := s.Store.GetServiceAccount(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	direct, err := s.Store.ListPrincipalGrants(ctx, store.PrincipalService, serviceID)
	if err != nil {
		return nil, err
	}
	for _, g := range direct {
		add(g, false, "direct", serviceID, sa.Name)
	}
	roles, err := s.Store.ListPrincipalRoles(ctx, store.PrincipalService, serviceID)
	if err != nil {
		return nil, err
	}
	for _, r := range roles {
		if err := s.collectRoleGrants(ctx, r, seen, add); err != nil {
			return nil, err
		}
	}
	out := make([]EffectiveGrant, 0, len(seen))
	for _, eg := range seen {
		out = append(out, *eg)
	}
	return out, nil
}

// Check reports whether a principal may (app, category, path).
func (s *Service) Check(ctx context.Context, principalType, principalID, app, category, path string) (bool, error) {
	var grants []EffectiveGrant
	var err error
	switch principalType {
	case store.PrincipalUser:
		grants, err = s.EffectiveGrants(ctx, principalID)
	case store.PrincipalService:
		grants, err = s.ServiceEffectiveGrants(ctx, principalID)
	default:
		return false, fmt.Errorf("unsupported principal type %q", principalType)
	}
	if err != nil {
		return false, err
	}
	for _, g := range grants {
		if MatchGrant(g.AppID, g.Category, g.Path, app, category, path) {
			return true, nil
		}
	}
	return false, nil
}

// IntersectScopes returns owner's grants filtered by token scopes (intersection).
func IntersectScopes(owner []EffectiveGrant, scopes []store.TokenScope) []EffectiveGrant {
	if len(scopes) == 0 {
		return nil
	}
	var out []EffectiveGrant
	for _, g := range owner {
		for _, sc := range scopes {
			if MatchGrant(sc.AppID, sc.Category, sc.Path, g.AppID, g.Category, g.Path) ||
				MatchGrant(g.AppID, g.Category, g.Path, sc.AppID, sc.Category, sc.Path) {
				// Keep the narrower of the two.
				path := g.Path
				if MatchPath(g.Path, sc.Path) && !MatchPath(sc.Path, g.Path) {
					path = sc.Path
				} else if MatchPath(sc.Path, g.Path) {
					path = g.Path
				}
				cat := g.Category
				if sc.Category != "" && sc.Category != "*" {
					cat = sc.Category
				}
				app := g.AppID
				if sc.AppID != "" && sc.AppID != "*" {
					app = sc.AppID
				}
				out = append(out, EffectiveGrant{AppID: app, Category: cat, Path: path})
				break
			}
		}
	}
	return out
}

// FilterGrantsByCategory returns grants matching app/category.
func FilterGrantsByCategory(grants []EffectiveGrant, app, category string) []EffectiveGrant {
	var out []EffectiveGrant
	for _, g := range grants {
		if app != "" && g.AppID != app {
			continue
		}
		if category != "" && g.Category != category {
			continue
		}
		out = append(out, g)
	}
	return out
}

// WhoHasPermission finds principals with a matching grant.
func (s *Service) WhoHasPermission(ctx context.Context, app, category, path string) ([]map[string]any, error) {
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
			if MatchGrant(g.AppID, g.Category, g.Path, app, category, path) {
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

// ParseScopesJSON parses token scopes.
func ParseScopesJSON(s string) ([]store.TokenScope, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var scopes []store.TokenScope
	if err := json.Unmarshal([]byte(s), &scopes); err != nil {
		return nil, err
	}
	return scopes, nil
}

// SeedAdmin creates a local admin user with full Routes access to core apps.
func (s *Service) SeedAdmin(ctx context.Context, username, password string) (*store.User, error) {
	existing, err := s.Store.GetUserByUsername(ctx, username)
	if err == nil {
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
		ID: NewID(), Username: username, Email: username + "@localhost",
		DisplayName: "Administrator", PasswordHash: hash, IsLocal: true,
	}
	if err := s.Store.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	role := &store.Role{ID: NewID(), Name: "GateDock_Admin", Label: "GateDock Administrator", Description: "Full access"}
	if err := s.Store.CreateRole(ctx, role); err != nil {
		return nil, err
	}
	if err := s.Store.AssignRole(ctx, store.PrincipalUser, u.ID, role.ID); err != nil {
		return nil, err
	}
	for _, appID := range []string{"iam", "inventory", "audit", "apidocs", "*"} {
		g := &store.Grant{
			ID: NewID(), PrincipalType: store.PrincipalRole, PrincipalID: role.ID,
			AppID: appID, Category: "Routes", Path: "/*",
		}
		if err := s.Store.CreateGrant(ctx, g); err != nil {
			return nil, err
		}
	}
	// Also grant wildcard on any app category for fine-grained checks in demos.
	g := &store.Grant{
		ID: NewID(), PrincipalType: store.PrincipalRole, PrincipalID: role.ID,
		AppID: "*", Category: "*", Path: "/*",
	}
	_ = s.Store.CreateGrant(ctx, g)
	return u, nil
}

// HasRouteAccess checks Routes category for an app path.
func (s *Service) HasRouteAccess(ctx context.Context, grants []EffectiveGrant, appID, routePath string) bool {
	for _, g := range grants {
		if (g.Category == "Routes" || g.Category == "*") && MatchGrant(g.AppID, g.Category, g.Path, appID, "Routes", routePath) {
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
