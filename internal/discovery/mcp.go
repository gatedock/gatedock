package discovery

import (
	"encoding/json"
	"strings"
)

// MCPTool is one tool from a Docked App's native MCP tools/list response.
type MCPTool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema,omitempty"`
	Annotations json.RawMessage `json:"annotations,omitempty"`
	Meta        map[string]any  `json:"_meta,omitempty"`
}

// MCPToolsListResult is the JSON-RPC result of tools/list.
type MCPToolsListResult struct {
	Tools []MCPTool `json:"tools"`
}

// ParseMCPToolsList unmarshals a tools/list result object.
func ParseMCPToolsList(raw json.RawMessage) ([]MCPTool, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var res MCPToolsListResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	return res.Tools, nil
}

// ToolRequires resolves the Routes permission path for a native MCP tool (RFC 04 §2).
// Preference: _meta.gatedock.requires → route requires for _meta.gatedock.path → "" (any Routes grant).
func ToolRequires(tool MCPTool, doc *Document) (requires string, anyGrant bool) {
	if g := gatedockMeta(tool.Meta); g != nil {
		if req, ok := g["requires"].(string); ok && strings.TrimSpace(req) != "" {
			return strings.TrimSpace(req), false
		}
		if path, ok := g["path"].(string); ok && strings.TrimSpace(path) != "" {
			p := strings.TrimSpace(path)
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			if doc != nil {
				for i := range doc.Routes {
					rt := &doc.Routes[i]
					if RoutePatternMatch(rt.Path, p) {
						if rt.Requires != nil && *rt.Requires != "" {
							return *rt.Requires, false
						}
						return "", true
					}
				}
			}
		}
	}
	return "", true
}

func gatedockMeta(meta map[string]any) map[string]any {
	if meta == nil {
		return nil
	}
	raw, ok := meta["gatedock"]
	if !ok {
		return nil
	}
	switch v := raw.(type) {
	case map[string]any:
		return v
	default:
		return nil
	}
}

// ToolAllowed reports whether the caller may invoke tool under Routes RBAC.
func ToolAllowed(tool MCPTool, doc *Document, appID string, allow func(appID, requiresPath string) bool, hasAny func(appID string) bool) bool {
	req, anyGrant := ToolRequires(tool, doc)
	if anyGrant || req == "" {
		return hasAny(appID)
	}
	return allow(appID, req)
}

// PublicToolName builds the Gateway-facing name {instance_id}__{local_name}.
func PublicToolName(instanceID, localName string) string {
	return instanceID + "__" + localName
}

// SplitPublicToolName splits on the first "__". ok is false if the separator is missing.
func SplitPublicToolName(public string) (instanceID, localName string, ok bool) {
	i := strings.Index(public, "__")
	if i <= 0 || i+2 >= len(public) {
		return "", "", false
	}
	return public[:i], public[i+2:], true
}
