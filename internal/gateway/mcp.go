package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

const mcpProtocolVersion = "2025-11-25"

// handleMCP is the unified Streamable HTTP MCP front door (RFC 04 phase 1).
// Auth is Bearer PAT/service token only; session cookies are rejected.
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := iam.NewID()
	parentID := r.Header.Get("X-GateDock-Request-ID")

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if origin := r.Header.Get("Origin"); origin != "" && !s.mcpOriginAllowed(origin) {
		s.auditMCP(r, requestID, parentID, nil, "mcp", "POST", "/mcp", 403, store.OutcomeDeny, store.DenyUnauthenticated, start)
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}

	id, denyReason := s.resolveMCPCaller(r)
	if id == nil {
		s.auditMCP(r, requestID, parentID, nil, "mcp", "POST", "/mcp", 401, store.OutcomeDeny, store.ReasonNote(denyReason, ""), start)
		w.Header().Set("WWW-Authenticate", `Bearer realm="gatedock"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var msg mcpJSONRPC
	if err := json.Unmarshal(body, &msg); err != nil || msg.JSONRPC != "2.0" || msg.Method == "" {
		writeMCPError(w, msg.ID, -32700, "parse error")
		return
	}

	// Notifications have no id and must not receive a response body.
	if msg.ID == nil && strings.HasPrefix(msg.Method, "notifications/") {
		s.auditMCP(r, requestID, parentID, id, "mcp", msg.Method, "/mcp", 202, store.OutcomeAllow, "", start)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch msg.Method {
	case "initialize":
		s.auditMCP(r, requestID, parentID, id, "mcp", msg.Method, "/mcp", 200, store.OutcomeAllow, "", start)
		writeMCPResult(w, msg.ID, map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities": map[string]any{
				"tools": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    "gatedock",
				"version": "0.1.0",
			},
		})
	case "ping":
		s.auditMCP(r, requestID, parentID, id, "mcp", msg.Method, "/mcp", 200, store.OutcomeAllow, "", start)
		writeMCPResult(w, msg.ID, map[string]any{})
	case "tools/list":
		tools := s.listMCPTools(id)
		s.auditMCP(r, requestID, parentID, id, "mcp", msg.Method, "/mcp", 200, store.OutcomeAllow, "", start)
		writeMCPResult(w, msg.ID, map[string]any{"tools": tools})
	case "tools/call":
		s.handleMCPToolsCall(w, r, id, msg, requestID, parentID, start)
	default:
		s.auditMCP(r, requestID, parentID, id, "mcp", msg.Method, "/mcp", 200, store.OutcomeDeny, store.ReasonNote(store.DenyBadRequest, "method not found"), start)
		writeMCPError(w, msg.ID, -32601, "method not found")
	}
}

type mcpJSONRPC struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleMCPToolsCall(w http.ResponseWriter, r *http.Request, id *auth.Identity, msg mcpJSONRPC, requestID, parentID string, start time.Time) {
	var params mcpCallParams
	if err := json.Unmarshal(msg.Params, &params); err != nil || params.Name == "" {
		s.auditMCP(r, requestID, parentID, id, "mcp", "tools/call", "/mcp", 200, store.OutcomeDeny, store.ReasonNote(store.DenyBadRequest, "invalid params"), start)
		writeMCPError(w, msg.ID, -32602, "invalid params")
		return
	}
	appID, localName, ok := discovery.SplitPublicToolName(params.Name)
	if !ok {
		s.auditMCP(r, requestID, parentID, id, "mcp", "tools/call", params.Name, 200, store.OutcomeDeny, store.ReasonNote(store.DenyBadRequest, "invalid tool name"), start)
		writeMCPError(w, msg.ID, -32602, "invalid tool name")
		return
	}

	snap, found := s.Registry.Get(appID)
	if !found || !snap.Enabled || snap.Doc == nil || snap.Doc.MCPURL == "" {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 200, store.OutcomeDeny, store.ReasonNote(store.DenyUnknownApp, appID), start)
		writeMCPError(w, msg.ID, -32000, "unknown tool")
		return
	}
	if snap.Stale || !snap.Healthy {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 200, store.OutcomeDeny, store.ReasonNote(store.DenyAppUnavailable, appID), start)
		writeMCPError(w, msg.ID, -32000, "docked app unavailable")
		return
	}

	var tool *discovery.MCPTool
	for i := range snap.MCPTools {
		if snap.MCPTools[i].Name == localName {
			tool = &snap.MCPTools[i]
			break
		}
	}
	if tool == nil {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 200, store.OutcomeDeny, store.ReasonNote(store.DenyUnknownTool, params.Name), start)
		writeMCPError(w, msg.ID, -32000, "unknown tool")
		return
	}

	allow := s.mcpAllow(id)
	if !discovery.ToolAllowed(*tool, appID, allow) {
		need := discovery.ToolRequires(*tool, appID)
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 403, store.OutcomeDeny, store.ReasonNote(store.DenyMissingPermission, need), start)
		writeMCPError(w, msg.ID, -32001, "permission denied")
		return
	}

	app, err := s.Store.GetDockedApp(r.Context(), appID)
	if err != nil {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 502, store.OutcomeError, store.ErrorUpstreamUnreachable, start)
		writeMCPError(w, msg.ID, -32000, "app unavailable")
		return
	}
	upstreamURL := discovery.ResolveURL(app.BaseURL, snap.Doc.MCPURL)
	if upstreamURL == "" {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 502, store.OutcomeError, store.ErrorUpstreamBadResponse, start)
		writeMCPError(w, msg.ID, -32000, "bad mcp_url")
		return
	}

	args := params.Arguments
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	upstreamPayload := struct {
		JSONRPC string        `json:"jsonrpc"`
		ID      any           `json:"id"`
		Method  string        `json:"method"`
		Params  mcpCallParams `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      jsonRawOrOne(msg.ID),
		Method:  "tools/call",
		Params:  mcpCallParams{Name: localName, Arguments: args},
	}
	upstreamBody, err := json.Marshal(upstreamPayload)
	if err != nil {
		writeMCPError(w, msg.ID, -32603, "internal error")
		return
	}

	ureq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, upstreamURL, bytes.NewReader(upstreamBody))
	if err != nil {
		writeMCPError(w, msg.ID, -32603, "internal error")
		return
	}
	ureq.Header.Set("Content-Type", "application/json")
	ureq.Header.Set("Accept", "application/json")
	ureq.Header.Set("MCP-Protocol-Version", mcpProtocolVersion)
	s.injectIdentity(ureq, id, appID, requestID, false)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(ureq)
	if err != nil {
		status, note := upstreamFailure(err)
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, status, store.OutcomeError, note, start)
		writeMCPError(w, msg.ID, -32000, "upstream error")
		return
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, 502, store.OutcomeError, store.ErrorUpstreamBadResponse, start)
		writeMCPError(w, msg.ID, -32000, "upstream error")
		return
	}
	note := resp.Header.Get("X-GateDock-Audit-Note")
	status := resp.StatusCode
	if status == 0 {
		status = 200
	}
	note = filledAppNote(note, status, resp.Status)
	s.auditMCP(r, requestID, parentID, id, appID, "tools/call", params.Name, status, forwardedOutcome(status), note, start)

	// Prefer returning the upstream JSON-RPC envelope when valid; otherwise wrap as error.
	if json.Valid(respBody) {
		var probe map[string]any
		if json.Unmarshal(respBody, &probe) == nil {
			if _, hasResult := probe["result"]; hasResult || probe["error"] != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(respBody)
				return
			}
		}
	}
	if status >= 400 {
		writeMCPError(w, msg.ID, -32000, "upstream error")
		return
	}
	writeMCPResult(w, msg.ID, map[string]any{
		"content": []any{map[string]any{"type": "text", "text": string(respBody)}},
	})
}

func (s *Server) listMCPTools(id *auth.Identity) []map[string]any {
	allow := s.mcpAllow(id)
	out := make([]map[string]any, 0)
	for _, snap := range s.Registry.Snapshot() {
		if !snap.Enabled || snap.Doc == nil || snap.Doc.MCPURL == "" || snap.Stale || !snap.Healthy {
			continue
		}
		for _, tool := range snap.MCPTools {
			if !discovery.ToolAllowed(tool, snap.ID, allow) {
				continue
			}
			item := map[string]any{
				"name": discovery.PublicToolName(snap.ID, tool.Name),
			}
			if tool.Title != "" {
				item["title"] = tool.Title
			}
			if tool.Description != "" {
				item["description"] = tool.Description
			}
			if len(tool.InputSchema) > 0 {
				var schema any
				if json.Unmarshal(tool.InputSchema, &schema) == nil {
					item["inputSchema"] = schema
				}
			} else {
				item["inputSchema"] = map[string]any{"type": "object"}
			}
			if len(tool.Annotations) > 0 {
				var ann any
				if json.Unmarshal(tool.Annotations, &ann) == nil {
					item["annotations"] = ann
				}
			}
			if tool.Meta != nil {
				item["_meta"] = tool.Meta
			}
			out = append(out, item)
		}
	}
	return out
}

func (s *Server) mcpAllow(id *auth.Identity) func(appID, requiresPath string) bool {
	return func(appID, requiresPath string) bool {
		need := requiresPath
		if !strings.HasPrefix(need, "/Routes/") && need != "/*" {
			need = iam.RoutePermissionPath(appID, need)
		}
		return s.identityAllows(id, need)
	}
}

// resolveMCPCaller accepts Bearer PAT/service tokens only (no session cookie).
func (s *Server) resolveMCPCaller(r *http.Request) (*auth.Identity, string) {
	authz := r.Header.Get("Authorization")
	if len(authz) < 8 || !strings.EqualFold(authz[:7], "Bearer ") {
		return nil, store.DenyUnauthenticated
	}
	id, err := s.Sessions.Resolve(r)
	if err == nil {
		if id.TokenID == "" {
			// Cookie fell through somehow — still reject for /mcp.
			return nil, store.DenyUnauthenticated
		}
		return id, ""
	}
	if errors.Is(err, store.ErrTokenRevoked) {
		return nil, store.DenyTokenRevoked
	}
	return nil, store.DenyUnauthenticated
}

func (s *Server) mcpOriginAllowed(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	pub := strings.TrimSpace(s.Cfg.PublicURL)
	if pub == "" {
		return true
	}
	pu, err := url.Parse(pub)
	if err != nil || pu.Host == "" {
		return true
	}
	return strings.EqualFold(u.Host, pu.Host)
}

func (s *Server) auditMCP(r *http.Request, requestID, parentID string, id *auth.Identity, appID, method, path string, status int, outcome, note string, start time.Time) {
	e := &store.AuditEvent{
		RequestID: requestID, ParentRequestID: parentID,
		AppID: appID, Method: method, Path: path,
		Status: status, Outcome: outcome,
		SourceIP:  auth.ClientIP(r),
		LatencyMS: time.Since(start).Milliseconds(), AuditNote: audit.LimitNote(note), EventType: "request",
		Channel: store.ChannelMCP,
	}
	if id != nil {
		e.ActorUserID = id.UserID
		e.ActorUsername = id.Username
		e.CallerType = id.CallerType
		e.TokenID = id.TokenID
	}
	s.Audit.Record(r.Context(), e)
}

func writeMCPResult(w http.ResponseWriter, id json.RawMessage, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      jsonRawOrNull(id),
		"result":  result,
	})
}

func writeMCPError(w http.ResponseWriter, id json.RawMessage, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      jsonRawOrNull(id),
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}

func jsonRawOrNull(id json.RawMessage) any {
	if len(id) == 0 {
		return nil
	}
	return json.RawMessage(id)
}

func jsonRawOrOne(id json.RawMessage) any {
	if len(id) == 0 {
		return 1
	}
	return json.RawMessage(id)
}
