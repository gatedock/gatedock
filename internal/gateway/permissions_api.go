package gateway

import (
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/iam"
)

func (s *Server) handlePermissionCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDirectoryRead(w, r) {
		return
	}
	leaves := s.collectPermissionLeaves(r)
	writeJSON(w, map[string]any{
		"permissions": iam.AssignableCatalog(leaves),
	})
}

func (s *Server) handlePermissionHolders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireDirectoryRead(w, r) {
		return
	}
	path := strings.TrimSpace(r.URL.Query().Get("path"))
	if path == "" {
		http.Error(w, `{"error":"path required"}`, http.StatusBadRequest)
		return
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if err := iam.ValidateResolvedPath(path); err != nil {
		http.Error(w, `{"error":"invalid permission path"}`, http.StatusBadRequest)
		return
	}
	holders, err := s.IAM.PrincipalsWithPermission(r.Context(), path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if holders == nil {
		holders = []iam.PermissionHolder{}
	}
	writeJSON(w, map[string]any{
		"path":       path,
		"principals": holders,
	})
}

func (s *Server) collectPermissionLeaves(r *http.Request) []iam.PermissionLeafInput {
	apps, err := s.Store.ListDockedApps(r.Context())
	if err != nil {
		return nil
	}
	var leaves []iam.PermissionLeafInput
	seenApp := map[string]bool{}
	for _, snap := range s.Registry.Snapshot() {
		seenApp[snap.ID] = true
		if !snap.Enabled {
			continue
		}
		leaves = append(leaves, s.leavesFromSnapshot(r, snap)...)
	}
	for _, app := range apps {
		if seenApp[app.ID] || !app.Enabled {
			continue
		}
		cat, err := discovery.ParsePermissionsJSON([]byte(app.PermissionsJSON))
		if err != nil || cat == nil {
			continue
		}
		leaves = append(leaves, leavesFromCatalog(app.ID, cat)...)
		leaves = append(leaves, pathDerivedRouteLeaves(discovery.AppSnapshot{ID: app.ID})...)
	}
	return s.appendIAMCatalogLeaves(r, leaves)
}

func (s *Server) appendIAMCatalogLeaves(r *http.Request, leaves []iam.PermissionLeafInput) []iam.PermissionLeafInput {
	seen := map[string]bool{}
	for _, leaf := range leaves {
		seen[leaf.Path] = true
	}
	add := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		leaves = append(leaves, iam.PermissionLeafInput{Path: path, AppID: "iam"})
	}
	for _, path := range iam.BuiltInIAMPermissions() {
		add(path)
	}
	if !seen[PermMetadataRead] {
		seen[PermMetadataRead] = true
		leaves = append(leaves, iam.PermissionLeafInput{Path: PermMetadataRead, AppID: "gateway"})
	}
	base := append([]iam.PermissionLeafInput(nil), leaves...)
	for _, leaf := range base {
		if strings.HasPrefix(leaf.Path, iam.PermGrantsPrefix+"/") || leaf.Path == iam.PermGrantsPrefix {
			continue
		}
		add(iam.GrantAdminPath(leaf.Path))
	}
	if s.Store != nil {
		if groups, err := s.Store.ListGroups(r.Context()); err == nil {
			for _, g := range groups {
				add(iam.GroupModifyMembersPath(g.ID))
			}
		}
	}
	return leaves
}

func (s *Server) leavesFromSnapshot(r *http.Request, snap discovery.AppSnapshot) []iam.PermissionLeafInput {
	cat := snap.Permissions
	if cat == nil && snap.Doc != nil {
		cat = discovery.CatalogFromLeaves(snap.Doc.Permissions)
	}
	if cat == nil {
		return pathDerivedRouteLeaves(snap)
	}
	leaves := leavesFromCatalog(snap.ID, cat)
	return append(leaves, pathDerivedRouteLeaves(snap)...)
}

func pathDerivedRouteLeaves(snap discovery.AppSnapshot) []iam.PermissionLeafInput {
	seen := map[string]bool{}
	var leaves []iam.PermissionLeafInput
	add := func(path string) {
		path = strings.TrimSpace(path)
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		leaves = append(leaves, iam.PermissionLeafInput{Path: path, AppID: snap.ID})
	}
	if snap.Doc != nil {
		for _, page := range snap.Doc.Pages() {
			add(discovery.RouteGrantPath(snap.ID, page.Path))
		}
	}
	for _, p := range discovery.OpenAPIPaths(snap.OpenAPI) {
		add(discovery.RouteGrantPath(snap.ID, p))
	}
	add("/Routes/" + snap.ID + "/*")
	return leaves
}

func leavesFromCatalog(appID string, cat *discovery.PermissionsCatalog) []iam.PermissionLeafInput {
	var leaves []iam.PermissionLeafInput
	add := func(path string) {
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		if exp, err := discovery.ExpandAppID(path, appID); err == nil {
			path = exp
		}
		leaves = append(leaves, iam.PermissionLeafInput{Path: path, AppID: appID})
	}
	if cat == nil {
		return nil
	}
	if len(cat.Permissions) > 0 {
		for _, leaf := range cat.Permissions {
			if leaf.Path != "" {
				add(leaf.Path)
			}
		}
		return leaves
	}
	for _, c := range cat.Categories {
		for _, n := range c.Children {
			if n.Path != "" {
				add(n.Path)
			}
		}
	}
	return leaves
}
