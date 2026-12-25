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

// Document is the App Discovery response (RFC 02).
type Document struct {
	DiscoveryVersion    string       `json:"discoveryVersion"`
	ID                  string       `json:"id,omitempty"`
	Name                string       `json:"name"`
	Version             string       `json:"version,omitempty"`
	UIMode              string       `json:"uiMode"`
	Entry               string       `json:"entry,omitempty"`
	Nav                 []NavItem    `json:"nav,omitempty"`
	Routes              []Route      `json:"routes"`
	Health              *Health      `json:"health,omitempty"`
	PermissionsEndpoint string       `json:"permissionsEndpoint,omitempty"`
	PresetRoles         []PresetRole `json:"presetRoles,omitempty"`
	Dependencies        []Dependency `json:"dependencies,omitempty"`
	OpenAPIURL          string       `json:"openapi_url,omitempty"`
	MCPURL              string       `json:"mcp_url,omitempty"`
}

// NavItem is one sidebar entry.
type NavItem struct {
	Category           string `json:"category"`
	Label              string `json:"label"`
	Path               string `json:"path"`
	RequiredPermission string `json:"requiredPermission,omitempty"`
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

// Health is the health check path.
type Health struct {
	Path string `json:"path"`
}

// PresetRole is advertised by a Docked App.
type PresetRole struct {
	Name        string   `json:"name"`
	Label       string   `json:"label,omitempty"`
	Permissions []string `json:"permissions"`
}

// Dependency declares a required peer Docked App.
type Dependency struct {
	App      string `json:"app"`
	Optional bool   `json:"optional,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// PermissionsCatalog is the permissionsEndpoint response.
type PermissionsCatalog struct {
	Categories []PermissionCategory `json:"categories"`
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
	Path  string `json:"path"`
	Label string `json:"label"`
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

// ParseDocument unmarshals and lightly validates discovery JSON.
func ParseDocument(data []byte) (*Document, error) {
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	if d.DiscoveryVersion == "" || d.Name == "" || d.UIMode == "" {
		return nil, errInvalid("missing required discovery fields")
	}
	switch d.UIMode {
	case UIModeMounted, UIModeServerRendered, UIModeAPIOnly:
	default:
		return nil, errInvalid(fmt.Sprintf("unknown uiMode %q (valid: %s, %s, %s)", d.UIMode, UIModeMounted, UIModeServerRendered, UIModeAPIOnly))
	}
	return &d, nil
}

type invalidError string

func (e invalidError) Error() string { return string(e) }
func errInvalid(msg string) error    { return invalidError(msg) }

// MergeNav builds the merged Category→Page sidebar from inventory apps.
func MergeNav(apps []AppSnapshot) []MergedNavItem {
	var items []MergedNavItem
	for _, app := range apps {
		if !app.Enabled || app.Doc == nil {
			continue
		}
		for _, n := range app.Doc.Nav {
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
			items = append(items, MergedNavItem{
				AppID: app.ID, Category: cat, Label: label, Path: path,
				Href: "/apps/" + app.ID + path,
				RequiredPermission: n.RequiredPermission,
				Order: n.Order, Icon: n.Icon, UIMode: app.Doc.UIMode,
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
