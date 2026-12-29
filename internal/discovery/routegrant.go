package discovery

import (
	"encoding/json"
	"strings"
)

// RouteGrantPath is the Gateway grant for a Docked App request path.
// /apps/<id>/ maps to /Routes/<id>; /apps/<id>/api/add maps to /Routes/<id>/api/add.
func RouteGrantPath(appID, requestPath string) string {
	p := strings.TrimSpace(requestPath)
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimSuffix(p, "/")
	}
	if p == "/" {
		return "/Routes/" + appID
	}
	return "/Routes/" + appID + p
}

// OpenAPIPaths returns the path keys from an OpenAPI 3 document.
func OpenAPIPaths(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	paths, _ := root["paths"].(map[string]any)
	if len(paths) == 0 {
		return nil
	}
	out := make([]string, 0, len(paths))
	for p := range paths {
		if strings.TrimSpace(p) == "" {
			continue
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		out = append(out, p)
	}
	return out
}
