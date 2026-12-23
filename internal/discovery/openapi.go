package discovery

import (
	"encoding/json"
	"strings"
)

// openAPIMethods are HTTP methods that appear as path-item keys in OpenAPI 3.
var openAPIMethods = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true,
	"options": true, "head": true, "patch": true, "trace": true,
}

// RewriteOpenAPIForGateway sets servers to the Gateway mount /apps/<id>
// and returns normalized OpenAPI 3 JSON. Paths are left relative to that base.
func RewriteOpenAPIForGateway(raw []byte, appID string) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	doc["servers"] = []any{
		map[string]any{"url": "/apps/" + appID},
	}
	return json.Marshal(doc)
}

// RouteAllowed reports whether the caller may use a discovery route (Routes category, default deny).
func RouteAllowed(rt *Route, appID string, allow func(appID, requiresPath string) bool, hasAny func(appID string) bool) bool {
	if rt == nil {
		return false
	}
	if rt.Requires != nil && *rt.Requires != "" {
		return allow(appID, *rt.Requires)
	}
	return hasAny(appID)
}

// FilterOpenAPI keeps only path operations the caller is allowed to invoke via Gateway routes.
// allow(appID, requiresPath) checks Routes grants; hasAny(appID) is used when requires is null.
func FilterOpenAPI(rewritten []byte, appID string, doc *Document, allow func(appID, requiresPath string) bool, hasAny func(appID string) bool) ([]byte, error) {
	var root map[string]any
	if err := json.Unmarshal(rewritten, &root); err != nil {
		return nil, err
	}
	paths, _ := root["paths"].(map[string]any)
	if paths == nil {
		paths = map[string]any{}
	}
	filtered := make(map[string]any, len(paths))
	for path, item := range paths {
		ops, ok := item.(map[string]any)
		if !ok {
			continue
		}
		kept := make(map[string]any)
		for k, v := range ops {
			lk := strings.ToLower(k)
			if !openAPIMethods[lk] {
				kept[k] = v
				continue
			}
			rt := FindRoute(doc, path, strings.ToUpper(lk))
			if !RouteAllowed(rt, appID, allow, hasAny) {
				continue
			}
			kept[k] = v
		}
		hasOp := false
		for k := range kept {
			if openAPIMethods[strings.ToLower(k)] {
				hasOp = true
				break
			}
		}
		if hasOp {
			filtered[path] = kept
		}
	}
	root["paths"] = filtered
	root["servers"] = []any{
		map[string]any{"url": "/apps/" + appID},
	}
	return json.Marshal(root)
}

// OpenAPIOperation is one filtered operation for the catalog UI.
type OpenAPIOperation struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Summary     string `json:"summary,omitempty"`
	GatewayPath string `json:"gateway_path"`
}

// CatalogApp is one Docked App entry in the OpenAPI catalog.
type CatalogApp struct {
	ID         string             `json:"id"`
	Name       string             `json:"name"`
	Version    string             `json:"version,omitempty"`
	SpecURL    string             `json:"spec_url"`
	Operations []OpenAPIOperation `json:"operations"`
}

// BuildCatalogEntry extracts allowed operations from a rewritten OpenAPI document.
func BuildCatalogEntry(appID, name, version string, rewritten []byte, doc *Document, allow func(appID, requiresPath string) bool, hasAny func(appID string) bool) (*CatalogApp, error) {
	filtered, err := FilterOpenAPI(rewritten, appID, doc, allow, hasAny)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(filtered, &root); err != nil {
		return nil, err
	}
	entry := &CatalogApp{
		ID: appID, Name: name, Version: version,
		SpecURL: "/api/openapi/" + appID + ".json",
	}
	paths, _ := root["paths"].(map[string]any)
	for path, item := range paths {
		ops, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for k, v := range ops {
			lk := strings.ToLower(k)
			if !openAPIMethods[lk] {
				continue
			}
			summary := ""
			if op, ok := v.(map[string]any); ok {
				if s, ok := op["summary"].(string); ok {
					summary = s
				} else if s, ok := op["operationId"].(string); ok {
					summary = s
				}
			}
			p := path
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			entry.Operations = append(entry.Operations, OpenAPIOperation{
				Method: strings.ToUpper(lk), Path: p, Summary: summary,
				GatewayPath: "/apps/" + appID + p,
			})
		}
	}
	// Stable-ish order: path then method.
	for i := 0; i < len(entry.Operations); i++ {
		for j := i + 1; j < len(entry.Operations); j++ {
			a, b := entry.Operations[i], entry.Operations[j]
			if a.Path > b.Path || (a.Path == b.Path && a.Method > b.Method) {
				entry.Operations[i], entry.Operations[j] = b, a
			}
		}
	}
	if len(entry.Operations) == 0 {
		return nil, nil
	}
	return entry, nil
}
