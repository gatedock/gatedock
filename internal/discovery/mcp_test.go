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
	req := "/Calc/*"
	doc := &Document{
		Routes: []Route{
			{Path: "/api/add", Methods: []string{"POST"}, Requires: &req},
			{Path: "/api/open", Methods: []string{"GET"}, Requires: nil},
		},
	}
	tool := MCPTool{
		Name: "add",
		Meta: map[string]any{"gatedock": map[string]any{"requires": "/Calc/*"}},
	}
	r, anyGrant := ToolRequires(tool, doc)
	if anyGrant || r != "/Calc/*" {
		t.Fatalf("requires meta: %q %v", r, anyGrant)
	}

	toolPath := MCPTool{
		Name: "add",
		Meta: map[string]any{"gatedock": map[string]any{"path": "/api/add"}},
	}
	r, anyGrant = ToolRequires(toolPath, doc)
	if anyGrant || r != "/Calc/*" {
		t.Fatalf("requires via path: %q %v", r, anyGrant)
	}

	bare := MCPTool{Name: "open"}
	r, anyGrant = ToolRequires(bare, doc)
	if !anyGrant || r != "" {
		t.Fatalf("bare tool: %q %v", r, anyGrant)
	}

	allow := func(appID, path string) bool { return appID == "calc-api" && path == "/Calc/*" }
	hasAny := func(appID string) bool { return appID == "calc-api" }
	if !ToolAllowed(tool, doc, "calc-api", allow, hasAny) {
		t.Fatal("expected allow with requires")
	}
	denyAllow := func(appID, path string) bool { return false }
	if ToolAllowed(tool, doc, "calc-api", denyAllow, hasAny) {
		t.Fatal("expected deny when requires not granted")
	}
	if !ToolAllowed(bare, doc, "calc-api", denyAllow, hasAny) {
		t.Fatal("bare tool uses hasAny")
	}
}

func TestParseMCPToolsList(t *testing.T) {
	raw := json.RawMessage(`{"tools":[{"name":"add","description":"Add","inputSchema":{"type":"object"}}]}`)
	tools, err := ParseMCPToolsList(raw)
	if err != nil || len(tools) != 1 || tools[0].Name != "add" {
		t.Fatalf("%v %+v", err, tools)
	}
}
