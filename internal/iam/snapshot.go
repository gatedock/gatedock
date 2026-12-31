package iam

import (
	"sync/atomic"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

const maxWalkDepth = 32

// EdgeSourceComputed marks in-memory membership for built-in roles.
const EdgeSourceComputed = "computed"

// PolicySnapshot is an immutable in-memory IAM + inventory view.
type PolicySnapshot struct {
	Version    int64
	LoadedAt   time.Time
	Principals map[string]store.Principal
	Edges      map[string][]store.PrincipalEdge // subject -> edges
	Grants     map[string][]store.Grant         // principal -> grants
	Apps       map[string]store.DockedApp
	Settings   map[string]string
}

// ExplainHop is one step in an inheritance chain.
type ExplainHop struct {
	PrincipalID string `json:"principal_id"`
	Type        string `json:"type"`
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
}

// ExplainResult is the permission simulator output.
type ExplainResult struct {
	Allowed     bool           `json:"allowed"`
	PrincipalID string         `json:"principal_id"`
	Path        string         `json:"path"`
	Chains      [][]ExplainHop `json:"chains"`
	GrantPath   string         `json:"grant_path,omitempty"`
	GrantID     string         `json:"grant_id,omitempty"`
}

// SnapshotHolder stores the latest PolicySnapshot.
type SnapshotHolder struct {
	ptr atomic.Pointer[PolicySnapshot]
}

// Load returns the current snapshot, or nil.
func (h *SnapshotHolder) Load() *PolicySnapshot {
	if h == nil {
		return nil
	}
	return h.ptr.Load()
}

// Store atomically replaces the snapshot.
func (h *SnapshotHolder) Store(s *PolicySnapshot) {
	h.ptr.Store(s)
}

// BuildSnapshot constructs an immutable snapshot from store rows.
func BuildSnapshot(version int64, principals []store.Principal, edges []store.PrincipalEdge, grants []store.Grant, apps []store.DockedApp, settings map[string]string, at time.Time) *PolicySnapshot {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	s := &PolicySnapshot{
		Version:    version,
		LoadedAt:   at,
		Principals: make(map[string]store.Principal, len(principals)),
		Edges:      map[string][]store.PrincipalEdge{},
		Grants:     map[string][]store.Grant{},
		Apps:       make(map[string]store.DockedApp, len(apps)),
		Settings:   settings,
	}
	if s.Settings == nil {
		s.Settings = map[string]string{}
	}
	for _, p := range principals {
		s.Principals[p.ID] = p
	}
	for _, e := range edges {
		if e.ExpiresAt != nil && !e.ExpiresAt.After(at) {
			continue
		}
		s.Edges[e.SubjectID] = append(s.Edges[e.SubjectID], e)
	}
	for _, g := range grants {
		if g.ExpiresAt != nil && !g.ExpiresAt.After(at) {
			continue
		}
		s.Grants[g.PrincipalID] = append(s.Grants[g.PrincipalID], g)
	}
	for _, a := range apps {
		s.Apps[a.ID] = a
	}
	s.attachComputedMembership()
	return s
}

// attachComputedMembership adds in-memory edges for built-in roles.
// These edges are never written to principal_edges.
func (s *PolicySnapshot) attachComputedMembership() {
	if s == nil {
		return
	}
	anonID, authID := s.builtInRoleIDs()
	if anonID == "" && authID == "" {
		return
	}
	for _, p := range s.Principals {
		if !p.Enabled {
			continue
		}
		switch p.Type {
		case store.PrincipalUser, store.PrincipalService, store.PrincipalApp:
			if authID != "" {
				s.Edges[p.ID] = append(s.Edges[p.ID], store.PrincipalEdge{
					SubjectID: p.ID, InheritsFromID: authID, Source: EdgeSourceComputed,
				})
			}
			if anonID != "" {
				s.Edges[p.ID] = append(s.Edges[p.ID], store.PrincipalEdge{
					SubjectID: p.ID, InheritsFromID: anonID, Source: EdgeSourceComputed,
				})
			}
		}
	}
}

func (s *PolicySnapshot) builtInRoleIDs() (anonymousID, authenticatedID string) {
	if s == nil {
		return "", ""
	}
	for _, p := range s.Principals {
		if !IsBuiltInPrincipal(p) {
			continue
		}
		switch p.Slug {
		case BuiltInAnonymousSlug:
			anonymousID = p.ID
		case BuiltInAuthenticatedSlug:
			authenticatedID = p.ID
		}
	}
	return anonymousID, authenticatedID
}

// AnonymousRoleID returns the built-in Anonymous role principal id, if seeded.
func (s *PolicySnapshot) AnonymousRoleID() string {
	id, _ := s.builtInRoleIDs()
	return id
}

// AuthenticatedRoleID returns the built-in Authenticated role principal id, if seeded.
func (s *PolicySnapshot) AuthenticatedRoleID() string {
	_, id := s.builtInRoleIDs()
	return id
}

// GlobalAdminRoleID returns the built-in Global Administrator role principal id, if seeded.
func (s *PolicySnapshot) GlobalAdminRoleID() string {
	if s == nil {
		return ""
	}
	for _, p := range s.Principals {
		if IsGlobalAdminPrincipal(p) {
			return p.ID
		}
	}
	return BuiltInGlobalAdminID
}

func (s *PolicySnapshot) principalActive(id string) bool {
	if s == nil {
		return false
	}
	p, ok := s.Principals[id]
	return ok && p.Enabled
}

// Allows reports whether principalID may access path using in-memory grants.
func (s *PolicySnapshot) Allows(principalID, path string) bool {
	if s == nil || !s.principalActive(principalID) {
		return false
	}
	path = normalizePath(path)
	for _, eg := range s.effective(principalID) {
		if MatchPath(eg.Path, path) {
			return true
		}
	}
	return false
}

// AllowsRoute checks a Gateway /Routes/<app>/... request.
func (s *PolicySnapshot) AllowsRoute(principalID, appID, requestPath string) bool {
	return s.Allows(principalID, RoutePermissionPath(appID, requestPath))
}

// ScopesAllow reports whether token scopes cover path. Nil/empty scopes mean unscoped.
func ScopesAllow(scopes []string, path string) bool {
	if len(scopes) == 0 {
		return true
	}
	path = normalizePath(path)
	for _, sc := range scopes {
		if MatchPath(sc, path) {
			return true
		}
	}
	return false
}

// Explain returns whether access is allowed and the inheritance chain(s).
func (s *PolicySnapshot) Explain(principalID, path string) ExplainResult {
	res := ExplainResult{PrincipalID: principalID, Path: normalizePath(path)}
	if s == nil || !s.principalActive(principalID) {
		return res
	}
	path = res.Path
	type frame struct {
		id    string
		chain []ExplainHop
		depth int
	}
	start := s.hop(principalID)
	queue := []frame{{id: principalID, chain: []ExplainHop{start}, depth: 0}}
	seen := map[string]bool{principalID: true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth > maxWalkDepth {
			continue
		}
		if !s.principalActive(cur.id) && cur.id != principalID {
			continue
		}
		for _, g := range s.Grants[cur.id] {
			if MatchPath(g.Path, path) {
				res.Allowed = true
				res.GrantPath = g.Path
				res.GrantID = g.ID
				chain := append([]ExplainHop{}, cur.chain...)
				chain = append(chain, ExplainHop{PrincipalID: g.ID, Type: "grant", Slug: g.Path, DisplayName: g.Path})
				res.Chains = append(res.Chains, chain)
			}
		}
		for _, e := range s.Edges[cur.id] {
			if seen[e.InheritsFromID] {
				continue
			}
			seen[e.InheritsFromID] = true
			next := append([]ExplainHop{}, cur.chain...)
			next = append(next, s.hop(e.InheritsFromID))
			queue = append(queue, frame{id: e.InheritsFromID, chain: next, depth: cur.depth + 1})
		}
	}
	return res
}

func (s *PolicySnapshot) hop(id string) ExplainHop {
	p, ok := s.Principals[id]
	if !ok {
		return ExplainHop{PrincipalID: id}
	}
	return ExplainHop{PrincipalID: p.ID, Type: p.Type, Slug: p.Slug, DisplayName: p.DisplayName}
}

func (s *PolicySnapshot) effective(principalID string) []store.Grant {
	var out []store.Grant
	seenP := map[string]bool{}
	var walk func(string, int)
	walk = func(id string, depth int) {
		if depth > maxWalkDepth || seenP[id] {
			return
		}
		seenP[id] = true
		if id != principalID && !s.principalActive(id) {
			return
		}
		out = append(out, s.Grants[id]...)
		for _, e := range s.Edges[id] {
			walk(e.InheritsFromID, depth+1)
		}
	}
	walk(principalID, 0)
	return out
}

// EffectiveGrants returns grants with inheritance provenance.
func (s *PolicySnapshot) EffectiveGrants(principalID string) []EffectiveGrant {
	if s == nil || !s.principalActive(principalID) {
		return nil
	}
	seen := map[string]*EffectiveGrant{}
	type frame struct {
		id, sourceType, sourceID, sourceName string
		inherited                            bool
		depth                                int
	}
	root := s.Principals[principalID]
	queue := []frame{{id: principalID, sourceType: "direct", sourceID: principalID, sourceName: root.Slug, depth: 0}}
	visited := map[string]bool{}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth > maxWalkDepth || visited[cur.id] {
			continue
		}
		visited[cur.id] = true
		if cur.id != principalID && !s.principalActive(cur.id) {
			continue
		}
		for _, g := range s.Grants[cur.id] {
			key := g.Path
			if existing, ok := seen[key]; ok {
				if existing.Inherited && !cur.inherited {
					existing.Inherited = false
					existing.InheritedFrom = ""
					existing.SourceType = cur.sourceType
					existing.SourceID = cur.sourceID
					existing.SourceName = cur.sourceName
					existing.GrantID = g.ID
				}
				continue
			}
			cat, app, _ := SplitPath(g.Path)
			eg := &EffectiveGrant{
				AppID: app, Category: cat, Path: g.Path,
				Inherited: cur.inherited, SourceType: cur.sourceType, SourceID: cur.sourceID, SourceName: cur.sourceName, GrantID: g.ID,
			}
			if cur.inherited {
				eg.InheritedFrom = cur.sourceName
			}
			seen[key] = eg
		}
		for _, e := range s.Edges[cur.id] {
			p := s.Principals[e.InheritsFromID]
			st := p.Type
			name := p.Slug
			if p.Type == store.PrincipalGroup {
				name = "group:" + p.Slug
			} else if p.Type == store.PrincipalRole {
				label := p.DisplayName
				if label == "" {
					label = p.Slug
				}
				if IsBuiltInPrincipal(p) {
					name = "built-in role:" + label
				} else {
					name = "role:" + label
				}
			}
			queue = append(queue, frame{
				id: e.InheritsFromID, sourceType: st, sourceID: p.ID, sourceName: name, inherited: true, depth: cur.depth + 1,
			})
		}
	}
	out := make([]EffectiveGrant, 0, len(seen))
	for _, eg := range seen {
		out = append(out, *eg)
	}
	return out
}

// HasAnyAppRoute reports whether the principal has any /Routes/<app> grant.
func (s *PolicySnapshot) HasAnyAppRoute(principalID, appID string) bool {
	if s == nil {
		return false
	}
	prefix := "/Routes/" + appID
	for _, g := range s.effective(principalID) {
		if g.Path == "/*" || g.Path == "/Routes/*" || g.Path == prefix || g.Path == prefix+"/*" || MatchPath(g.Path, prefix) || MatchPath(prefix+"/*", g.Path) {
			return true
		}
		if MatchPath(g.Path, prefix+"/x") {
			return true
		}
	}
	return false
}
