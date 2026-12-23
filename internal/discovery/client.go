package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client fetches App Discovery and permission catalogs.
type Client struct {
	HTTP *http.Client
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

// FetchDiscovery GETs the discovery document.
func (c *Client) FetchDiscovery(ctx context.Context, baseURL, discoveryPath, key string) (*Document, []byte, error) {
	if discoveryPath == "" {
		discoveryPath = "/.well-known/gatedock"
	}
	url := strings.TrimRight(baseURL, "/") + discoveryPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	if key != "" {
		req.Header.Set("X-GateDock-Discovery-Key", key)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, body, fmt.Errorf("discovery %s: %s", url, resp.Status)
	}
	doc, err := ParseDocument(body)
	if err != nil {
		return nil, body, err
	}
	return doc, body, nil
}

// FetchPermissions GETs the permission catalog.
func (c *Client) FetchPermissions(ctx context.Context, baseURL, endpoint, key string) (*PermissionsCatalog, []byte, error) {
	url := strings.TrimRight(baseURL, "/") + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	if key != "" {
		req.Header.Set("X-GateDock-Discovery-Key", key)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, body, fmt.Errorf("permissions %s: %s", url, resp.Status)
	}
	var cat PermissionsCatalog
	if err := json.Unmarshal(body, &cat); err != nil {
		return nil, body, err
	}
	return &cat, body, nil
}

// FetchChildren GETs a dynamic childrenEndpoint.
func (c *Client) FetchChildren(ctx context.Context, baseURL, endpoint, key string) ([]PermissionNode, error) {
	url := strings.TrimRight(baseURL, "/") + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("X-GateDock-Discovery-Key", key)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("children %s: %s", url, resp.Status)
	}
	var nodes []PermissionNode
	if err := json.Unmarshal(body, &nodes); err != nil {
		// Some apps wrap as {"children":[...]}
		var wrap struct {
			Children []PermissionNode `json:"children"`
		}
		if err2 := json.Unmarshal(body, &wrap); err2 != nil {
			return nil, err
		}
		return wrap.Children, nil
	}
	return nodes, nil
}

// FetchOpenAPI GETs an OpenAPI document from openapiURL (absolute or relative to baseURL).
// The discovery key is sent when the URL is on the Docked App's base host.
func (c *Client) FetchOpenAPI(ctx context.Context, baseURL, openapiURL, key string) ([]byte, error) {
	if openapiURL == "" {
		return nil, fmt.Errorf("empty openapi_url")
	}
	url := openapiURL
	if !strings.HasPrefix(openapiURL, "http://") && !strings.HasPrefix(openapiURL, "https://") {
		if !strings.HasPrefix(openapiURL, "/") {
			openapiURL = "/" + openapiURL
		}
		url = strings.TrimRight(baseURL, "/") + openapiURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if key != "" && strings.HasPrefix(url, strings.TrimRight(baseURL, "/")) {
		req.Header.Set("X-GateDock-Discovery-Key", key)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openapi %s: %s", url, resp.Status)
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("openapi %s: not JSON", url)
	}
	return body, nil
}

// FetchMCPTools POSTs tools/list to the Docked App's mcp_url (absolute or relative to baseURL).
// The discovery key is sent when the URL is on the Docked App's base host.
func (c *Client) FetchMCPTools(ctx context.Context, baseURL, mcpURL, key string) ([]MCPTool, error) {
	if mcpURL == "" {
		return nil, fmt.Errorf("empty mcp_url")
	}
	url := mcpURL
	if !strings.HasPrefix(mcpURL, "http://") && !strings.HasPrefix(mcpURL, "https://") {
		if !strings.HasPrefix(mcpURL, "/") {
			mcpURL = "/" + mcpURL
		}
		url = strings.TrimRight(baseURL, "/") + mcpURL
	}
	payload := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("MCP-Protocol-Version", "2025-11-25")
	if key != "" && strings.HasPrefix(url, strings.TrimRight(baseURL, "/")) {
		req.Header.Set("X-GateDock-Discovery-Key", key)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mcp tools/list %s: %s", url, resp.Status)
	}
	var rpc struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &rpc); err != nil {
		return nil, fmt.Errorf("mcp tools/list %s: not JSON-RPC: %w", url, err)
	}
	if rpc.Error != nil {
		return nil, fmt.Errorf("mcp tools/list %s: %s (%d)", url, rpc.Error.Message, rpc.Error.Code)
	}
	return ParseMCPToolsList(rpc.Result)
}

// ResolveURL joins a relative path with baseURL, or returns absolute URLs unchanged.
func ResolveURL(baseURL, ref string) string {
	if ref == "" {
		return ""
	}
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return ref
	}
	if !strings.HasPrefix(ref, "/") {
		ref = "/" + ref
	}
	return strings.TrimRight(baseURL, "/") + ref
}

// CheckHealth probes the Docked App health endpoint.
func (c *Client) CheckHealth(ctx context.Context, baseURL, healthPath string) (bool, string) {
	if healthPath == "" {
		return true, "no health path"
	}
	url := strings.TrimRight(baseURL, "/") + healthPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err.Error()
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, "ok"
	}
	return false, resp.Status
}
