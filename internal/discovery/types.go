// Package discovery implements App Discovery client, cache, and nav merge.
package discovery

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// UI Mode values advertised by Docked Apps (RFC 02).
const (
	UIModeMounted        = "mounted"
	UIModeServerRendered = "server-rendered"
	UIModeAPIOnly        = "api-only"
)

const (
	// WellKnownMetadataPath is the default Docking Protocol metadata document path.
	WellKnownMetadataPath = "/.well-known/gatedock/metadata.json"
)

// Document is the resolved App Discovery document (RFC 02).
// navigation, permissions, roles, and openapi are inline. Only Name is required on the wire.
type Document struct {
	ID                  string           `json:"id,omitempty"`
	Name                string           `json:"name"`
	Version             string           `json:"version,omitempty"`
	DefaultUIMode       string           `json:"defaultUIMode"`
	DefaultScriptModule string           `json:"defaultScriptModule,omitempty"`
	Provides            []string         `json:"provides,omitempty"`
	Requires            []Requirement    `json:"requires,omitempty"`
	Packages            []Package        `json:"packages,omitempty"`
	Tags                []string         `json:"tags,omitempty"`
	Navigation          []NavItem        `json:"navigation"`
	Permissions         []PermissionLeaf `json:"permissions,omitempty"`
	Roles               []AppRole        `json:"roles"`
	OpenAPI             json.RawMessage  `json:"openapi,omitempty"`
	MCPURL              string           `json:"mcp_url,omitempty"`
	ManifestURL         string           `json:"manifestURL,omitempty"`
	RegisteredBase      string           `json:"registeredBase,omitempty"`
}

// EffectiveUIMode returns defaultUIMode, or server-rendered when it is empty.
func (d *Document) EffectiveUIMode() string {
	if d == nil || d.DefaultUIMode == "" {
		return UIModeServerRendered
	}
	return d.DefaultUIMode
}

// Pages returns the document's navigation entries.
func (d *Document) Pages() []NavItem {
	if d == nil {
		return nil
	}
	return d.Navigation
}

// NavItem is one sidebar Page or sub-menu.
// A Page has Path. A sub-menu omits Path and sets Menu to its navigation path
// (for example "Accounting" or "Accounting/Reports"). A Page may set Menu to
// attach under an existing sub-menu in the same category.
type NavItem struct {
	Category           string   `json:"category"`
	Label              string   `json:"label"`
	Path               string   `json:"path,omitempty"`
	Menu               string   `json:"menu,omitempty"`
	RequiredPermission string   `json:"requiredPermission,omitempty"`
	UIMode             string   `json:"uiMode,omitempty"`
	ScriptModule       string   `json:"scriptModule,omitempty"`
	Order              int      `json:"order,omitempty"`
	Icon               string   `json:"icon,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	tagsSet            bool
}

// IsMenu reports whether this navigation entry declares a sub-menu rather than a Page.
func (n NavItem) IsMenu() bool {
	return strings.TrimSpace(n.Path) == "" && strings.TrimSpace(n.Menu) != ""
}

// AppRole is an app-provided (bundled) role advertised by a Docked App.
type AppRole struct {
	RoleID      string   `json:"roleId"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
}

// UnmarshalJSON accepts roleId and falls back to the old slug key.
func (r *AppRole) UnmarshalJSON(data []byte) error {
	var raw struct {
		RoleID      string   `json:"roleId"`
		Slug        string   `json:"slug"`
		Name        string   `json:"name"`
		Description string   `json:"description,omitempty"`
		Permissions []string `json:"permissions"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.RoleID = strings.TrimSpace(raw.RoleID)
	if r.RoleID == "" && strings.TrimSpace(raw.Slug) != "" {
		log.Printf("discovery: roles[].slug is deprecated; use roleId")
		r.RoleID = strings.TrimSpace(raw.Slug)
	} else if strings.TrimSpace(raw.Slug) != "" && strings.TrimSpace(raw.Slug) != r.RoleID {
		log.Printf("discovery: roles[].slug is ignored; using roleId %q", r.RoleID)
	}
	r.Name = raw.Name
	r.Description = raw.Description
	r.Permissions = raw.Permissions
	return nil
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
	ChildrenEndpoint string `json:"childrenEndpoint,omitempty"`
}

// MarshalJSON writes the permission as a path string.
func (p PermissionLeaf) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Path)
}

// UnmarshalJSON accepts a path string or the old {path, label} object.
func (p *PermissionLeaf) UnmarshalJSON(data []byte) error {
	data = bytesTrim(data)
	if len(data) == 0 || string(data) == "null" {
		return errInvalid("permission entry is empty")
	}
	if data[0] == '"' {
		var path string
		if err := json.Unmarshal(data, &path); err != nil {
			return err
		}
		p.Path = path
		p.ChildrenEndpoint = ""
		return nil
	}
	if data[0] != '{' {
		return errInvalid("permission entry must be a path string")
	}
	var obj struct {
		Path             string `json:"path"`
		Label            string `json:"label"`
		ChildrenEndpoint string `json:"childrenEndpoint"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	log.Printf("discovery: permission object form is deprecated; use a path string")
	p.Path = obj.Path
	p.ChildrenEndpoint = obj.ChildrenEndpoint
	return nil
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
	ChildrenEndpoint string `json:"childrenEndpoint,omitempty"`
}

// MergedNavItem is a sidebar entry after instance transforms.
type MergedNavItem struct {
	AppID              string   `json:"app_id"`
	Category           string   `json:"category"`
	Label              string   `json:"label"`
	LabelText          string   `json:"label_text,omitempty"`
	Path               string   `json:"path"`
	Href               string   `json:"href"`
	Menu               string   `json:"menu,omitempty"`
	Kind               string   `json:"kind,omitempty"`
	RequiredPermission string   `json:"required_permission,omitempty"`
	Order              int      `json:"order"`
	Icon               string   `json:"icon,omitempty"`
	UIMode             string   `json:"ui_mode"`
	ScriptModule       string   `json:"scriptModule,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	Down               bool     `json:"down,omitempty"`
}

// IsMenu reports whether this merged entry is a sub-menu folder.
func (it MergedNavItem) IsMenu() bool {
	return it.Kind == "menu"
}

// ParseDocument unmarshals a self-contained discovery document and applies defaults.
func ParseDocument(data []byte) (*Document, error) {
	meta, err := ParseMetadata(data)
	if err != nil {
		return nil, err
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
	items, warnings := mergeNav(apps)
	for _, w := range warnings {
		log.Printf("discovery: %s", w)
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
	aLabel, bLabel := a.LabelText, b.LabelText
	if aLabel == "" {
		aLabel = a.Label
	}
	if bLabel == "" {
		bLabel = b.Label
	}
	return aLabel < bLabel
}

// AppSnapshot is cached discovery state for one Docked App instance.
type AppSnapshot struct {
	ID               string
	Enabled          bool
	NavLabelOverride string
	CategoryOverride string
	Doc              *Document
	Permissions      *PermissionsCatalog
	// OpenAPI is the Gateway-rewritten (unfiltered) OpenAPI 3 document JSON, if advertised.
	OpenAPI []byte
	// MCPTools is the cached tools/list payload from mcp_url (local names, unprefixed).
	MCPTools []MCPTool
	Healthy  bool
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
			Path: leaf.Path, ChildrenEndpoint: leaf.ChildrenEndpoint,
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
			return nil, errInvalid("permissions must be an array of path strings")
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
			leaves = append(leaves, PermissionLeaf{Path: c.Path, ChildrenEndpoint: c.ChildrenEndpoint})
		}
		for _, n := range c.Children {
			leaves = append(leaves, PermissionLeaf{Path: n.Path, ChildrenEndpoint: n.ChildrenEndpoint})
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
