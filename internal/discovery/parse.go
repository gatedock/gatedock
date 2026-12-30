package discovery

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// Metadata is a parsed metadata.json document before hybrid path resolution.
type Metadata struct {
	Document
	NavigationPath  string
	PermissionsPath string
	RolesPath       string
	OpenAPIPath     string
	HealthPath      string
	rawNavigation   json.RawMessage
	rawPermissions  json.RawMessage
	rawRoles        json.RawMessage
	rawOpenAPI      json.RawMessage
}

type rawMetadata struct {
	DiscoveryVersion string          `json:"discoveryVersion"`
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Version          string          `json:"version"`
	DefaultUIMode    string          `json:"defaultUIMode"`
	UIMode           string          `json:"uiMode"`
	Entry            string          `json:"entry"`
	Provides         json.RawMessage `json:"provides"`
	Requires         json.RawMessage `json:"requires"`
	Packages         json.RawMessage `json:"packages"`
	Tags             json.RawMessage `json:"tags"`
	Navigation       json.RawMessage `json:"navigation"`
	Nav              json.RawMessage `json:"nav"`
	Permissions      json.RawMessage `json:"permissions"`
	Roles            json.RawMessage `json:"roles"`
	OpenAPI          json.RawMessage `json:"openapi"`
	Health           json.RawMessage `json:"health"`
	Routes           json.RawMessage `json:"routes"` // ignored; kept so old metadata still loads
	MCPURL           string          `json:"mcp_url"`
	ManifestURL      string          `json:"manifestURL"`
	RegisteredBase   string          `json:"registeredBase"`
	HealthURL        string          `json:"healthURL"`
}

// ParseMetadata unmarshals metadata.json and validates field types.
// Only name is required. Hybrid keys may be inline JSON or a path string.
func ParseMetadata(data []byte) (*Metadata, error) {
	data = bytesTrim(data)
	if len(data) == 0 || data[0] != '{' {
		return nil, errInvalid("metadata.json must be a JSON object")
	}
	var raw rawMetadata
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, errInvalid("metadata.json is not valid JSON")
	}
	if strings.TrimSpace(raw.Name) == "" {
		return nil, errInvalid("missing required field name")
	}

	mode := strings.TrimSpace(raw.DefaultUIMode)
	if mode == "" {
		mode = strings.TrimSpace(raw.UIMode)
	}
	if mode != "" {
		if err := validateUIMode(mode); err != nil {
			return nil, err
		}
	}

	provides, err := parseProvides(raw.Provides)
	if err != nil {
		return nil, err
	}
	requires, err := parseRequires(raw.Requires)
	if err != nil {
		return nil, err
	}
	packages, err := parsePackages(raw.Packages)
	if err != nil {
		return nil, err
	}
	warnIgnoredRoutes(raw.Routes)
	docTags, _ := parseTagList(raw.Tags, "metadata tags")
	healthPath, err := parseHealth(raw.Health)
	if err != nil {
		return nil, err
	}

	meta := &Metadata{
		Document: Document{
			DiscoveryVersion: raw.DiscoveryVersion,
			ID:               raw.ID,
			Name:             strings.TrimSpace(raw.Name),
			Version:          raw.Version,
			DefaultUIMode:    mode,
			UIMode:           raw.UIMode,
			Entry:            raw.Entry,
			Provides:         provides,
			Requires:         requires,
			Packages:         packages,
			Tags:             docTags,
			MCPURL:           raw.MCPURL,
			ManifestURL:      raw.ManifestURL,
			RegisteredBase:   raw.RegisteredBase,
			HealthURL:        raw.HealthURL,
			Health:           healthPath,
		},
		HealthPath:     healthPath,
		rawNavigation:  firstRaw(raw.Navigation, raw.Nav),
		rawPermissions: raw.Permissions,
		rawRoles:       raw.Roles,
		rawOpenAPI:     raw.OpenAPI,
	}

	if err := parseHybridNavigation(meta); err != nil {
		return nil, err
	}
	if err := parseHybridPermissions(meta); err != nil {
		return nil, err
	}
	if err := parseHybridRoles(meta); err != nil {
		return nil, err
	}
	if err := parseHybridOpenAPI(meta); err != nil {
		return nil, err
	}
	return meta, nil
}

func validateUIMode(mode string) error {
	switch mode {
	case UIModeMounted, UIModeServerRendered, UIModeAPIOnly:
		return nil
	default:
		return errInvalidf("unknown defaultUIMode %q (valid: %s, %s, %s)", mode, UIModeMounted, UIModeServerRendered, UIModeAPIOnly)
	}
}

func firstRaw(a, b json.RawMessage) json.RawMessage {
	if len(bytesTrim(a)) > 0 && string(bytesTrim(a)) != "null" {
		return a
	}
	return b
}

func parseProvides(raw json.RawMessage) ([]string, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, errInvalid("provides must be an array of capability strings")
	}
	return out, nil
}

func parseRequires(raw json.RawMessage) ([]Requirement, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, errInvalid("requires must be an array")
	}
	out := make([]Requirement, 0, len(items))
	for i, item := range items {
		item = bytesTrim(item)
		if len(item) == 0 {
			return nil, errInvalidf("requires[%d] is empty", i)
		}
		if item[0] == '"' {
			var s string
			if err := json.Unmarshal(item, &s); err != nil || strings.TrimSpace(s) == "" {
				return nil, errInvalidf("requires[%d] must be a capability or instance id string", i)
			}
			out = append(out, Requirement{Capability: s})
			continue
		}
		var req Requirement
		if err := json.Unmarshal(item, &req); err != nil {
			return nil, errInvalidf("requires[%d] must be a string or object", i)
		}
		if req.Capability == "" && req.App == "" {
			return nil, errInvalidf("requires[%d] needs capability or app", i)
		}
		out = append(out, req)
	}
	return out, nil
}

func parsePackages(raw json.RawMessage) ([]Package, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if raw[0] == '{' {
		var m map[string]string
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, errInvalid("packages object must map name to version string")
		}
		out := make([]Package, 0, len(m))
		for name, version := range m {
			if strings.TrimSpace(name) == "" {
				return nil, errInvalid("packages object keys must be non-empty names")
			}
			out = append(out, Package{Name: name, Version: version})
		}
		return out, nil
	}
	if raw[0] == '[' {
		var out []Package
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, errInvalid("packages array entries must be {name, version}")
		}
		for i, p := range out {
			if strings.TrimSpace(p.Name) == "" {
				return nil, errInvalidf("packages[%d] missing name", i)
			}
		}
		return out, nil
	}
	return nil, errInvalid("packages must be an object map or an array of {name, version}")
}

func warnIgnoredRoutes(raw json.RawMessage) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	log.Printf("discovery: metadata field routes is ignored; the Gateway authorizes /apps/<id>/<path> against /Routes/<id>/<path>")
}

func parseHealth(raw json.RawMessage) (string, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	if raw[0] != '"' {
		return "", errInvalid("health must be a path string")
	}
	var path string
	if err := json.Unmarshal(raw, &path); err != nil {
		return "", errInvalid("health must be a path string")
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errInvalid("health path string is empty")
	}
	return path, nil
}

func parseHybridNavigation(meta *Metadata) error {
	raw := bytesTrim(meta.rawNavigation)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var path string
		if err := json.Unmarshal(raw, &path); err != nil || strings.TrimSpace(path) == "" {
			return errInvalid("navigation path string is empty")
		}
		meta.NavigationPath = strings.TrimSpace(path)
		return nil
	}
	pages, err := decodeNavigation(raw)
	if err != nil {
		return err
	}
	meta.Navigation = pages
	return nil
}

func parseHybridPermissions(meta *Metadata) error {
	raw := bytesTrim(meta.rawPermissions)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var path string
		if err := json.Unmarshal(raw, &path); err != nil || strings.TrimSpace(path) == "" {
			return errInvalid("permissions path string is empty")
		}
		meta.PermissionsPath = strings.TrimSpace(path)
		return nil
	}
	leaves, err := decodePermissions(raw)
	if err != nil {
		return err
	}
	meta.Permissions = leaves
	return nil
}

func parseHybridRoles(meta *Metadata) error {
	raw := bytesTrim(meta.rawRoles)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var path string
		if err := json.Unmarshal(raw, &path); err != nil || strings.TrimSpace(path) == "" {
			return errInvalid("roles path string is empty")
		}
		meta.RolesPath = strings.TrimSpace(path)
		return nil
	}
	roles, err := decodeRoles(raw)
	if err != nil {
		return err
	}
	meta.Roles = roles
	return nil
}

func parseHybridOpenAPI(meta *Metadata) error {
	raw := bytesTrim(meta.rawOpenAPI)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var path string
		if err := json.Unmarshal(raw, &path); err != nil || strings.TrimSpace(path) == "" {
			return errInvalid("openapi path string is empty")
		}
		meta.OpenAPIPath = strings.TrimSpace(path)
		return nil
	}
	if raw[0] != '{' {
		return errInvalid("openapi must be an OpenAPI 3 object or a path string")
	}
	if !json.Valid(raw) {
		return errInvalid("openapi object is not valid JSON")
	}
	meta.OpenAPI = append(json.RawMessage(nil), raw...)
	return nil
}

func decodeNavigation(raw json.RawMessage) ([]NavItem, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 {
		return []NavItem{}, nil
	}
	if raw[0] == '[' {
		var pages []NavItem
		if err := json.Unmarshal(raw, &pages); err != nil {
			return nil, errInvalid("navigation must be an array of Pages")
		}
		return pages, validateNavigation(pages)
	}
	if raw[0] == '{' {
		var wrap struct {
			Navigation []NavItem `json:"navigation"`
			Nav        []NavItem `json:"nav"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return nil, errInvalid("navigation object must contain a navigation or nav array")
		}
		pages := wrap.Navigation
		if pages == nil {
			pages = wrap.Nav
		}
		if pages == nil {
			return nil, errInvalid("navigation object must contain a navigation or nav array")
		}
		return pages, validateNavigation(pages)
	}
	return nil, errInvalid("navigation must be an array, an object with a navigation array, or a path string")
}

func decodePermissions(raw json.RawMessage) ([]PermissionLeaf, error) {
	cat, err := ParsePermissionsJSON(raw)
	if err != nil {
		return nil, err
	}
	if cat.Permissions != nil {
		return cat.Permissions, nil
	}
	return leavesFromLegacyCatalog(cat.Categories), nil
}

func decodeRoles(raw json.RawMessage) ([]AppRole, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 {
		return []AppRole{}, nil
	}
	if raw[0] == '[' {
		var roles []AppRole
		if err := json.Unmarshal(raw, &roles); err != nil {
			return nil, errInvalid("roles must be an array of role objects")
		}
		return roles, validateRoles(roles)
	}
	if raw[0] == '{' {
		var wrap struct {
			Roles []AppRole `json:"roles"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil || wrap.Roles == nil {
			return nil, errInvalid("roles object must contain a roles array")
		}
		return wrap.Roles, validateRoles(wrap.Roles)
	}
	return nil, errInvalid("roles must be an array, an object with a roles array, or a path string")
}

func validateNavigation(pages []NavItem) error {
	for i, p := range pages {
		if strings.TrimSpace(p.Category) == "" || strings.TrimSpace(p.Label) == "" {
			return errInvalidf("navigation[%d] requires category and label", i)
		}
		menu := strings.TrimSpace(p.Menu)
		path := strings.TrimSpace(p.Path)
		if path == "" {
			if menu == "" {
				return errInvalidf("navigation[%d] requires path, or menu for a sub-menu", i)
			}
			if _, err := NormalizeMenuPath(menu); err != nil {
				return errInvalidf("navigation[%d]: %s", i, err.Error())
			}
			continue
		}
		if menu != "" {
			if _, err := NormalizeMenuPath(menu); err != nil {
				return errInvalidf("navigation[%d]: %s", i, err.Error())
			}
		}
		if p.UIMode != "" {
			if err := validateUIMode(p.UIMode); err != nil {
				return errInvalidf("navigation[%d]: %s", i, err.Error())
			}
		}
	}
	return nil
}

func validateRoles(roles []AppRole) error {
	seen := map[string]bool{}
	for i, r := range roles {
		if strings.TrimSpace(r.Slug) == "" || strings.TrimSpace(r.Name) == "" {
			return errInvalidf("roles[%d] requires slug and name", i)
		}
		if r.Permissions == nil {
			return errInvalidf("roles[%d] requires permissions", i)
		}
		if seen[r.Slug] {
			return errInvalidf("roles[%d] duplicate slug %q", i, r.Slug)
		}
		seen[r.Slug] = true
	}
	return nil
}

func applyInlineDefaults(doc *Document, appID string) error {
	if doc.DefaultUIMode == "" {
		doc.DefaultUIMode = doc.UIMode
	}
	if doc.DefaultUIMode == "" {
		doc.DefaultUIMode = UIModeServerRendered
	}
	if err := validateUIMode(doc.DefaultUIMode); err != nil {
		return err
	}
	doc.UIMode = doc.DefaultUIMode
	if doc.Navigation == nil {
		if doc.Nav != nil {
			doc.Navigation = doc.Nav
		} else {
			doc.Navigation = []NavItem{}
		}
	}
	doc.Nav = doc.Navigation
	if doc.Roles == nil {
		doc.Roles = []AppRole{}
	}
	if doc.Permissions == nil {
		label := "All routes"
		doc.Permissions = []PermissionLeaf{{Path: defaultRouteGrant(appID), Label: label}}
	}
	if err := validateNavigation(doc.Navigation); err != nil {
		return err
	}
	applyNavTags(doc)
	if err := validateRoles(doc.Roles); err != nil {
		return err
	}
	if needsMountedEntry(doc) && strings.TrimSpace(doc.Entry) == "" {
		return errInvalid("entry is required when the effective UI Mode is mounted")
	}
	return nil
}

func defaultRouteGrant(appID string) string {
	if appID == "" {
		return "/Routes/{app-id}/*"
	}
	return "/Routes/" + appID + "/*"
}

func needsMountedEntry(doc *Document) bool {
	if doc.EffectiveUIMode() == UIModeMounted {
		return true
	}
	for _, p := range doc.Pages() {
		if p.UIMode == UIModeMounted {
			return true
		}
	}
	return false
}

// ExpandAppID replaces the exact {app-id} sentinel and rejects any other brace token.
func ExpandAppID(s, appID string) (string, error) {
	if s == "" || !strings.ContainsAny(s, "{}") {
		return s, nil
	}
	if appID == "" {
		return "", errInvalid("cannot expand {app-id} without an instance id")
	}
	out := strings.ReplaceAll(s, "{app-id}", appID)
	if strings.ContainsAny(out, "{}") {
		return "", errInvalidf("path %q contains a brace token other than {app-id}", s)
	}
	return out, nil
}

func expandDocument(doc *Document, appID string) error {
	if appID == "" {
		return nil
	}
	for i := range doc.Navigation {
		if strings.TrimSpace(doc.Navigation[i].RequiredPermission) == "" {
			continue
		}
		exp, err := ExpandAppID(doc.Navigation[i].RequiredPermission, appID)
		if err != nil {
			return err
		}
		if err := validateDeclaredRoutePerm(exp, appID); err != nil {
			return err
		}
		doc.Navigation[i].RequiredPermission = exp
	}
	doc.Nav = doc.Navigation
	for i := range doc.Permissions {
		exp, err := ExpandAppID(doc.Permissions[i].Path, appID)
		if err != nil {
			return err
		}
		if err := validateDeclaredRoutePerm(exp, appID); err != nil {
			return err
		}
		doc.Permissions[i].Path = exp
		if doc.Permissions[i].ChildrenEndpoint != "" {
			child, err := ExpandAppID(doc.Permissions[i].ChildrenEndpoint, appID)
			if err != nil {
				return err
			}
			doc.Permissions[i].ChildrenEndpoint = child
		}
	}
	for i := range doc.Roles {
		for j, p := range doc.Roles[i].Permissions {
			exp, err := ExpandAppID(p, appID)
			if err != nil {
				return err
			}
			if err := validateDeclaredRoutePerm(exp, appID); err != nil {
				return err
			}
			if strings.Contains(exp, "*") {
				return errInvalidf("role %q permission %q must be a concrete leaf", doc.Roles[i].Slug, p)
			}
			doc.Roles[i].Permissions[j] = exp
		}
	}
	return nil
}

func validateDeclaredRoutePerm(path, appID string) error {
	if path == "" || !strings.HasPrefix(path, "/Routes/") {
		return nil
	}
	prefix := "/Routes/" + appID
	if path == prefix || strings.HasPrefix(path, prefix+"/") {
		return nil
	}
	return errInvalidf("/Routes permission %q must resolve under /Routes/%s/...", path, appID)
}

func validateAdvertisedLeaves(leaves []PermissionLeaf, synthesized bool) error {
	if synthesized {
		return nil
	}
	for i, leaf := range leaves {
		if strings.TrimSpace(leaf.Path) == "" {
			return errInvalidf("permissions[%d] missing path", i)
		}
		if strings.Contains(leaf.Path, "*") {
			return errInvalidf("permissions[%d] path %q must be a concrete leaf", i, leaf.Path)
		}
	}
	return nil
}

func marshalResolved(doc *Document) ([]byte, error) {
	return json.Marshal(doc)
}

func wrapFetchError(kind, url string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s %s: %w", kind, url, err)
}
