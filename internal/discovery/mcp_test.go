package discovery

import (
	"encoding/json"
	"testing"
)

func TestSplitPublicToolName(t *testing.T) {
	id, local, ok := SplitPublicToolName("calc-api__add")
	if !ok || id != "calc-api" || local != "add" {
		t.Fatalf("got %q %q %v", id, local, ok)
	}
	if _, _, ok := SplitPublicToolName("nounderscore"); ok {
		t.Fatal("expected fail")
	}
	if _, _, ok := SplitPublicToolName("__add"); ok {
		t.Fatal("expected fail empty instance")
	}
	if _, _, ok := SplitPublicToolName("calc__"); ok {
		t.Fatal("expected fail empty local")
	}
	id, local, ok = SplitPublicToolName("rc-east__list__extensions")
	if !ok || id != "rc-east" || local != "list__extensions" {
		t.Fatalf("first-split: %q %q", id, local)
	}
}

func TestToolRequiresAndAllowed(t *testing.T) {
	tool := MCPTool{
		Name: "add",
		Meta: map[string]any{"gatedock": map[string]any{"requires": "/Routes/{app-id}/api/add", "path": "/api/add"}},
	}
	r := ToolRequires(tool, "calc-api")
	if r != "/Routes/calc-api/api/add" {
		t.Fatalf("path should win: %q", r)
	}

	toolPath := MCPTool{
		Name: "add",
		Meta: map[string]any{"gatedock": map[string]any{"path": "/api/add"}},
	}
	r = ToolRequires(toolPath, "calc-api")
	if r != "/Routes/calc-api/api/add" {
		t.Fatalf("requires via path: %q", r)
	}

	bare := MCPTool{Name: "open"}
	r = ToolRequires(bare, "calc-api")
	if r != "/Routes/calc-api/*" {
		t.Fatalf("bare tool: %q", r)
	}

	allow := func(appID, path string) bool { return appID == "calc-api" && path == "/Routes/calc-api/api/add" }
	if !ToolAllowed(tool, "calc-api", allow) {
		t.Fatal("expected allow with path grant")
	}
	denyAllow := func(appID, path string) bool { return false }
	if ToolAllowed(tool, "calc-api", denyAllow) {
		t.Fatal("expected deny when path grant missing")
	}
	if ToolAllowed(bare, "calc-api", denyAllow) {
		t.Fatal("bare tool requires instance wildcard")
	}
}

func TestParseMCPToolsList(t *testing.T) {
	raw := json.RawMessage(`{"tools":[{"name":"add","description":"Add","inputSchema":{"type":"object"}}]}`)
	tools, err := ParseMCPToolsList(raw)
	if err != nil || len(tools) != 1 || tools[0].Name != "add" {
		t.Fatalf("%v %+v", err, tools)
	}
}
