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
		leaves = append(leaves, leavesFromCatalog(app.ID, cat, nil)...)
		leaves = append(leaves, pathDerivedRouteLeaves(discovery.AppSnapshot{ID: app.ID})...)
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
	leaves := leavesFromCatalog(snap.ID, cat, func(endpoint string) []discovery.PermissionNode {
		app, err := s.Store.GetDockedApp(r.Context(), snap.ID)
		if err != nil {
			return nil
		}
		nodes, err := s.Registry.Client.FetchChildren(r.Context(), app.BaseURL, endpoint, app.DiscoveryKey)
		if err != nil {
			return nil
		}
		return nodes
	})
	return append(leaves, pathDerivedRouteLeaves(snap)...)
}

func pathDerivedRouteLeaves(snap discovery.AppSnapshot) []iam.PermissionLeafInput {
	seen := map[string]bool{}
	var leaves []iam.PermissionLeafInput
	add := func(path, label string) {
		path = strings.TrimSpace(path)
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		leaves = append(leaves, iam.PermissionLeafInput{Path: path, Label: label, AppID: snap.ID})
	}
	if snap.Doc != nil {
		for _, page := range snap.Doc.Pages() {
			add(discovery.RouteGrantPath(snap.ID, page.Path), page.Label)
		}
	}
	for _, p := range discovery.OpenAPIPaths(snap.OpenAPI) {
		add(discovery.RouteGrantPath(snap.ID, p), p)
	}
	add("/Routes/"+snap.ID+"/*", snap.ID+" routes")
	return leaves
}

func leavesFromCatalog(appID string, cat *discovery.PermissionsCatalog, fetch func(string) []discovery.PermissionNode) []iam.PermissionLeafInput {
	var leaves []iam.PermissionLeafInput
	add := func(path, label string) {
		path = strings.TrimSpace(path)
		if path == "" {
			return
		}
		if exp, err := discovery.ExpandAppID(path, appID); err == nil {
			path = exp
		}
		leaves = append(leaves, iam.PermissionLeafInput{Path: path, Label: label, AppID: appID})
	}
	fetched := map[string]bool{}
	var walkNodes func(nodes []discovery.PermissionNode)
	walkNodes = func(nodes []discovery.PermissionNode) {
		for _, n := range nodes {
			if n.Path != "" {
				add(n.Path, n.Label)
			}
			if n.ChildrenEndpoint != "" && fetch != nil && !fetched[n.ChildrenEndpoint] {
				fetched[n.ChildrenEndpoint] = true
				walkNodes(fetch(n.ChildrenEndpoint))
			}
		}
	}
	if cat == nil {
		return nil
	}
	if len(cat.Permissions) > 0 {
		for _, leaf := range cat.Permissions {
			if leaf.Path != "" {
				add(leaf.Path, leaf.Label)
			}
			if leaf.ChildrenEndpoint != "" && fetch != nil && !fetched[leaf.ChildrenEndpoint] {
				fetched[leaf.ChildrenEndpoint] = true
				walkNodes(fetch(leaf.ChildrenEndpoint))
			}
		}
		return leaves
	}
	for _, c := range cat.Categories {
		if c.ChildrenEndpoint != "" && fetch != nil && !fetched[c.ChildrenEndpoint] {
			fetched[c.ChildrenEndpoint] = true
			walkNodes(fetch(c.ChildrenEndpoint))
		}
		walkNodes(c.Children)
	}
	return leaves
}
