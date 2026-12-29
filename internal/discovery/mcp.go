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

// ToolRequires resolves the Routes permission path for a native MCP tool.
// Preference: _meta.gatedock.path (mapped to /Routes/<app-id>/<path>) →
// _meta.gatedock.requires → /Routes/<app-id>/* (whole instance).
func ToolRequires(tool MCPTool, appID string) string {
	if g := gatedockMeta(tool.Meta); g != nil {
		if path, ok := g["path"].(string); ok && strings.TrimSpace(path) != "" {
			return RouteGrantPath(appID, strings.TrimSpace(path))
		}
		if req, ok := g["requires"].(string); ok && strings.TrimSpace(req) != "" {
			need := strings.TrimSpace(req)
			if appID != "" {
				if exp, err := ExpandAppID(need, appID); err == nil {
					need = exp
				}
			}
			if !strings.HasPrefix(need, "/Routes/") && need != "/*" {
				need = RouteGrantPath(appID, need)
			}
			return need
		}
	}
	if appID == "" {
		return ""
	}
	return "/Routes/" + appID + "/*"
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
func ToolAllowed(tool MCPTool, appID string, allow func(appID, requiresPath string) bool) bool {
	req := ToolRequires(tool, appID)
	if req == "" {
		return false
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
