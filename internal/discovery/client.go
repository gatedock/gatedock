package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AssertionSigner issues Gateway discovery assertions.
type AssertionSigner interface {
	SignDiscovery(appID, baseURL string) (string, error)
}

// Client fetches App Discovery and permission catalogs.
type Client struct {
	HTTP   *http.Client
	Signer AssertionSigner
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			if len(via) > 0 && !sameOrigin(via[0].URL, req.URL) {
				return fmt.Errorf("discovery redirect left the Docked App origin")
			}
			return nil
		},
	}
}

func (c *Client) attachDiscoveryAssertion(req *http.Request, rawURL, appID, baseURL string) error {
	if c == nil || c.Signer == nil || appID == "" {
		return nil
	}
	if !hostMatches(rawURL, baseURL) {
		return nil
	}
	token, err := c.Signer.SignDiscovery(appID, baseURL)
	if err != nil {
		return fmt.Errorf("sign discovery assertion: %w", err)
	}
	req.Header.Set("X-GateDock-Assertion", token)
	return nil
}

// FetchDiscovery GETs and resolves the v0.5 discovery document.
// Prefer Discover when the instance id is known so {app-id} can be expanded.
func (c *Client) FetchDiscovery(ctx context.Context, baseURL, discoveryPath, appID string) (*Document, []byte, error) {
	res, err := c.Discover(ctx, baseURL, discoveryPath, appID)
	if err != nil {
		return nil, nil, err
	}
	return res.Doc, res.Raw, nil
}

func (c *Client) getRaw(ctx context.Context, rawURL, appID, baseURL string, limit int64) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	if err := c.attachDiscoveryAssertion(req, rawURL, appID, baseURL); err != nil {
		return nil, 0, err
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func (c *Client) getJSON(ctx context.Context, rawURL, appID, baseURL string) ([]byte, error) {
	return c.getJSONLimit(ctx, rawURL, appID, baseURL, 2<<20)
}

func (c *Client) getJSONLimit(ctx context.Context, rawURL, appID, baseURL string, limit int64) ([]byte, error) {
	body, status, err := c.getRaw(ctx, rawURL, appID, baseURL, limit)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return body, fmt.Errorf("%s", http.StatusText(status))
	}
	if !json.Valid(body) {
		return body, fmt.Errorf("not JSON")
	}
	return body, nil
}

func hostMatches(rawURL, baseURL string) bool {
	u, err1 := url.Parse(rawURL)
	b, err2 := url.Parse(baseURL)
	if err1 != nil || err2 != nil {
		return strings.HasPrefix(rawURL, strings.TrimRight(baseURL, "/"))
	}
	return sameOrigin(b, u)
}

// FetchPermissions GETs a permission catalog from an absolute or app-relative URL.
func (c *Client) FetchPermissions(ctx context.Context, baseURL, endpoint, appID string) (*PermissionsCatalog, []byte, error) {
	rawURL := endpoint
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		rawURL = strings.TrimRight(baseURL, "/") + ensureLeadingSlash(endpoint)
	}
	body, err := c.getJSON(ctx, rawURL, appID, baseURL)
	if err != nil {
		return nil, body, fmt.Errorf("permissions %s: %w", rawURL, err)
	}
	cat, err := ParsePermissionsJSON(body)
	if err != nil {
		return nil, body, err
	}
	return cat, body, nil
}

// FetchChildren GETs a dynamic childrenEndpoint.
func (c *Client) FetchChildren(ctx context.Context, baseURL, endpoint, appID string) ([]PermissionNode, error) {
	rawURL := endpoint
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		manifest := strings.TrimRight(baseURL, "/") + WellKnownMetadataPath
		resolved, err := ResolveDiscoveryURL(manifest, baseURL, endpoint)
		if err != nil {
			rawURL = strings.TrimRight(baseURL, "/") + ensureLeadingSlash(endpoint)
		} else {
			rawURL = resolved
		}
	}
	body, status, err := c.getRaw(ctx, rawURL, appID, baseURL, 2<<20)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("children %s: %s", rawURL, http.StatusText(status))
	}
	var nodes []PermissionNode
	if err := json.Unmarshal(body, &nodes); err != nil {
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
// A discovery assertion is sent when the URL is on the Docked App's base host.
func (c *Client) FetchOpenAPI(ctx context.Context, baseURL, openapiURL, appID string) ([]byte, error) {
	if openapiURL == "" {
		return nil, fmt.Errorf("empty openapi")
	}
	rawURL := openapiURL
	if !strings.HasPrefix(openapiURL, "http://") && !strings.HasPrefix(openapiURL, "https://") {
		manifest := strings.TrimRight(baseURL, "/") + WellKnownMetadataPath
		resolved, err := ResolveDiscoveryURL(manifest, baseURL, openapiURL)
		if err != nil {
			return nil, err
		}
		rawURL = resolved
	}
	body, err := c.getJSONLimit(ctx, rawURL, appID, baseURL, 4<<20)
	if err != nil {
		return nil, fmt.Errorf("openapi %s: %w", rawURL, err)
	}
	return body, nil
}

// FetchMCPTools POSTs tools/list to the Docked App's mcp_url (absolute or relative to baseURL).
// A discovery assertion is sent when the URL is on the Docked App's base host.
func (c *Client) FetchMCPTools(ctx context.Context, baseURL, mcpURL, appID string) ([]MCPTool, error) {
	if mcpURL == "" {
		return nil, fmt.Errorf("empty mcp_url")
	}
	rawURL := mcpURL
	if !strings.HasPrefix(mcpURL, "http://") && !strings.HasPrefix(mcpURL, "https://") {
		if !strings.HasPrefix(mcpURL, "/") {
			mcpURL = "/" + mcpURL
		}
		rawURL = strings.TrimRight(baseURL, "/") + mcpURL
	}
	payload := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("MCP-Protocol-Version", "2025-11-25")
	if err := c.attachDiscoveryAssertion(req, rawURL, appID, baseURL); err != nil {
		return nil, err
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
		return nil, fmt.Errorf("mcp tools/list %s: %s", rawURL, resp.Status)
	}
	var rpc struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &rpc); err != nil {
		return nil, fmt.Errorf("mcp tools/list %s: not JSON-RPC: %w", rawURL, err)
	}
	if rpc.Error != nil {
		return nil, fmt.Errorf("mcp tools/list %s: %s (%d)", rawURL, rpc.Error.Message, rpc.Error.Code)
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

// CheckHealth probes a resolved health URL. An empty URL is treated as healthy
// because a successful metadata.json fetch is the default health check.
func (c *Client) CheckHealth(ctx context.Context, healthURL, appID, baseURL string) (bool, string) {
	if healthURL == "" {
		return true, "ok"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return false, err.Error()
	}
	if err := c.attachDiscoveryAssertion(req, healthURL, appID, baseURL); err != nil {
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
