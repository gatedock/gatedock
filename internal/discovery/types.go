// Package discovery implements App Discovery client, cache, and nav merge.
package discovery

import (
	"encoding/json"
	"fmt"
	"strings"
)

// UI Mode values advertised by Docked Apps (RFC 02).
const (
	UIModeMounted        = "mounted"
	UIModeServerRendered = "server-rendered"
	UIModeAPIOnly        = "api-only"
)

const (
	// WellKnownMetadataPath is the v0.5 Docking Protocol discovery document.
	WellKnownMetadataPath = "/.well-known/gatedock/metadata.json"
	// LegacyDiscoveryPath is the pre-v0.5 discovery URL still accepted as auto-discovery.
	LegacyDiscoveryPath = "/.well-known/gatedock"
)

// Document is the resolved App Discovery document (RFC 02 v0.5).
// Hybrid keys are stored inline after discovery. Only Name is required on the wire.
type Document struct {
	DiscoveryVersion string           `json:"discoveryVersion,omitempty"`
	ID               string           `json:"id,omitempty"`
	Name             string           `json:"name"`
	Version          string           `json:"version,omitempty"`
	DefaultUIMode    string           `json:"defaultUIMode"`
	UIMode           string           `json:"uiMode,omitempty"` // deprecated alias kept for cached documents
	Entry            string           `json:"entry,omitempty"`
	Provides         []string         `json:"provides,omitempty"`
	Requires         []Requirement    `json:"requires,omitempty"`
	Packages         []Package        `json:"packages,omitempty"`
	Navigation       []NavItem        `json:"navigation"`
	Nav              []NavItem        `json:"nav,omitempty"` // deprecated alias
	Routes           []Route          `json:"routes"`
	Health           string           `json:"health,omitempty"`
	HealthURL        string           `json:"healthURL,omitempty"`
	Permissions      []PermissionLeaf `json:"permissions,omitempty"`
	Roles            []AppRole        `json:"roles"`
	OpenAPI          json.RawMessage  `json:"openapi,omitempty"`
	MCPURL           string           `json:"mcp_url,omitempty"`
	ManifestURL      string           `json:"manifestURL,omitempty"`
	RegisteredBase   string           `json:"registeredBase,omitempty"`
}

// EffectiveUIMode returns defaultUIMode, falling back to the deprecated uiMode field.
func (d *Document) EffectiveUIMode() string {
	if d == nil {
		return UIModeServerRendered
	}
	if d.DefaultUIMode != "" {
		return d.DefaultUIMode
	}
	if d.UIMode != "" {
		return d.UIMode
	}
	return UIModeServerRendered
}

// Pages returns navigation Pages, falling back to the deprecated nav field.
func (d *Document) Pages() []NavItem {
	if d == nil {
		return nil
	}
	if len(d.Navigation) > 0 {
		return d.Navigation
	}
	return d.Nav
}

// NavItem is one sidebar Page.
type NavItem struct {
	Category           string `json:"category"`
	Label              string `json:"label"`
	Path               string `json:"path"`
	RequiredPermission string `json:"requiredPermission,omitempty"`
	UIMode             string `json:"uiMode,omitempty"`
	Order              int    `json:"order,omitempty"`
	Icon               string `json:"icon,omitempty"`
}

// Route is a Gateway proxy rule.
type Route struct {
	Path     string   `json:"path"`
	Methods  []string `json:"methods,omitempty"`
	Requires *string  `json:"requires"`
	Scripts  bool     `json:"scripts,omitempty"`
}

// AppRole is an app-provided (bundled) role advertised by a Docked App.
type AppRole struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
}

// Requirement is one app-to-app dependency.
type Requirement struct {
	Capability string `json:"capability,omitempty"`
	App        string `json:"app,omitempty"`
	Optional   bool   `json:"optional,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// Package is one runtime or library inventory entry.
type Package struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// PermissionLeaf is one assignable catalog entry (RFC 02 §2.3).
type PermissionLeaf struct {
	Path             string `json:"path"`
	Label            string `json:"label"`
	ChildrenEndpoint string `json:"childrenEndpoint,omitempty"`
}

// PermissionsCatalog is the IAM Admin view of a Docked App catalog.
// Categories are derived from v0.5 leaf paths so the existing Admin UI keeps working.
type PermissionsCatalog struct {
	Permissions []PermissionLeaf     `json:"permissions,omitempty"`
	Categories  []PermissionCategory `json:"categories"`
}

// PermissionCategory is one assignable category tree.
type PermissionCategory struct {
	Category         string           `json:"category"`
	Path             string           `json:"path"`
	Label            string           `json:"label"`
	ChildrenEndpoint string           `json:"childrenEndpoint,omitempty"`
	Children         []PermissionNode `json:"children,omitempty"`
	Dynamic          bool             `json:"dynamic,omitempty"`
}

// PermissionNode is one grantable path.
type PermissionNode struct {
	Path             string `json:"path"`
	Label            string `json:"label"`
	ChildrenEndpoint string `json:"childrenEndpoint,omitempty"`
}

// MergedNavItem is a sidebar entry after instance transforms.
type MergedNavItem struct {
	AppID              string `json:"app_id"`
	Category           string `json:"category"`
	Label              string `json:"label"`
	Path               string `json:"path"`
	Href               string `json:"href"`
	RequiredPermission string `json:"required_permission,omitempty"`
	Order              int    `json:"order"`
	Icon               string `json:"icon,omitempty"`
	UIMode             string `json:"ui_mode"`
	Entry              string `json:"entry,omitempty"`
}

// ParseDocument unmarshals a resolved (inline) discovery document and applies defaults.
// Hybrid path strings are rejected here; Discover resolves those over HTTP.
func ParseDocument(data []byte) (*Document, error) {
	meta, err := ParseMetadata(data)
	if err != nil {
		return nil, err
	}
	if meta.NavigationPath != "" || meta.PermissionsPath != "" || meta.RolesPath != "" || meta.OpenAPIPath != "" {
		return nil, errInvalid("discovery document still has unresolved hybrid path strings")
	}
	doc := meta.Document
	if err := applyInlineDefaults(&doc, ""); err != nil {
		return nil, err
	}
	return &doc, nil
}

type invalidError string

func (e invalidError) Error() string { return string(e) }
func errInvalid(msg string) error    { return invalidError(msg) }

func errInvalidf(format string, args ...any) error {
	return errInvalid(fmt.Sprintf(format, args...))
}

// MergeNav builds the merged Category→Page sidebar from inventory apps.
func MergeNav(apps []AppSnapshot) []MergedNavItem {
	var items []MergedNavItem
	for _, app := range apps {
		if !app.Enabled || app.Doc == nil {
			continue
		}
		defaultMode := app.Doc.EffectiveUIMode()
		for _, n := range app.Doc.Pages() {
			cat := n.Category
			if app.CategoryOverride != "" {
				cat = app.CategoryOverride
			}
			label := n.Label
			if app.NavPrefix != "" {
				label = app.NavPrefix + " — " + label
			}
			path := n.Path
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			mode := n.UIMode
			if mode == "" {
				mode = defaultMode
			}
			items = append(items, MergedNavItem{
				AppID: app.ID, Category: cat, Label: label, Path: path,
				Href:               "/apps/" + app.ID + path,
				RequiredPermission: n.RequiredPermission,
				Order:              n.Order, Icon: n.Icon, UIMode: mode,
				Entry: app.Doc.Entry,
			})
		}
	}
	// Sort by category, order, label — simple insertion sort is fine for small N.
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if lessNav(items[j], items[i]) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	return items
}

func lessNav(a, b MergedNavItem) bool {
	if a.Category != b.Category {
		return a.Category < b.Category
	}
	if a.Order != b.Order {
		return a.Order < b.Order
	}
	return a.Label < b.Label
}

// AppSnapshot is cached discovery state for one Docked App instance.
type AppSnapshot struct {
	ID               string
	Enabled          bool
	NavPrefix        string
	CategoryOverride string
	Doc              *Document
	Permissions      *PermissionsCatalog
	// OpenAPI is the Gateway-rewritten (unfiltered) OpenAPI 3 document JSON, if advertised.
	OpenAPI []byte
	// MCPTools is the cached tools/list payload from mcp_url (local names, unprefixed).
	MCPTools []MCPTool
	Healthy  bool
	Stale    bool
}

// CatalogFromLeaves builds the IAM Admin catalog from v0.5 permission leaves.
func CatalogFromLeaves(leaves []PermissionLeaf) *PermissionsCatalog {
	cat := &PermissionsCatalog{
		Permissions: append([]PermissionLeaf(nil), leaves...),
		Categories:  []PermissionCategory{},
	}
	index := map[string]int{}
	for _, leaf := range leaves {
		seg := firstPathSegment(leaf.Path)
		if seg == "" {
			seg = "Permissions"
		}
		i, ok := index[seg]
		if !ok {
			cat.Categories = append(cat.Categories, PermissionCategory{
				Category: seg,
				Path:     "/" + seg,
				Label:    seg,
			})
			i = len(cat.Categories) - 1
			index[seg] = i
		}
		cat.Categories[i].Children = append(cat.Categories[i].Children, PermissionNode{
			Path: leaf.Path, Label: leaf.Label, ChildrenEndpoint: leaf.ChildrenEndpoint,
		})
		if leaf.ChildrenEndpoint != "" {
			cat.Categories[i].ChildrenEndpoint = leaf.ChildrenEndpoint
			cat.Categories[i].Dynamic = true
		}
	}
	return cat
}

// ParsePermissionsJSON accepts a v0.5 leaf list, a wrapped object, or a legacy category catalog.
func ParsePermissionsJSON(data []byte) (*PermissionsCatalog, error) {
	data = bytesTrim(data)
	if len(data) == 0 {
		return CatalogFromLeaves(nil), nil
	}
	if data[0] == '[' {
		var leaves []PermissionLeaf
		if err := json.Unmarshal(data, &leaves); err != nil {
			return nil, errInvalid("permissions must be an array of {path, label} leaves")
		}
		return CatalogFromLeaves(leaves), nil
	}
	var wrap struct {
		Permissions []PermissionLeaf     `json:"permissions"`
		Categories  []PermissionCategory `json:"categories"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return nil, errInvalid("permissions document is not valid JSON")
	}
	if len(wrap.Permissions) > 0 || (wrap.Categories == nil && wrap.Permissions != nil) {
		return CatalogFromLeaves(wrap.Permissions), nil
	}
	if wrap.Categories != nil {
		leaves := leavesFromLegacyCatalog(wrap.Categories)
		cat := CatalogFromLeaves(leaves)
		if len(leaves) == 0 {
			cat.Categories = wrap.Categories
		}
		return cat, nil
	}
	return CatalogFromLeaves(nil), nil
}

func leavesFromLegacyCatalog(cats []PermissionCategory) []PermissionLeaf {
	var leaves []PermissionLeaf
	for _, c := range cats {
		if c.ChildrenEndpoint != "" && len(c.Children) == 0 {
			leaves = append(leaves, PermissionLeaf{Path: c.Path, Label: c.Label, ChildrenEndpoint: c.ChildrenEndpoint})
		}
		for _, n := range c.Children {
			leaves = append(leaves, PermissionLeaf{Path: n.Path, Label: n.Label, ChildrenEndpoint: n.ChildrenEndpoint})
		}
	}
	return leaves
}

func firstPathSegment(path string) string {
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	if i := strings.IndexByte(path, '/'); i >= 0 {
		return path[:i]
	}
	return path
}

func bytesTrim(data []byte) []byte {
	return []byte(strings.TrimSpace(string(data)))
}
