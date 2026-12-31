package discovery

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMergeNav(t *testing.T) {
	react := &Document{
		DefaultUIMode:       "mounted",
		DefaultScriptModule: "/ui/calc-react.js",
		Navigation: []NavItem{
			{Category: "Calculators", Label: "React Calculator", Path: "/", Order: 10},
		},
	}
	php := &Document{
		DefaultUIMode: "server-rendered",
		Navigation: []NavItem{
			{Category: "Calculators", Label: "PHP Calculator", Path: "/", Order: 20},
		},
	}
	items := MergeNav([]AppSnapshot{
		{ID: "calc-react", Enabled: true, Doc: react},
		{ID: "calc-php", Enabled: true, Doc: php},
		{ID: "calc-react-east", Enabled: true, NavLabelOverride: "East — {label}", Doc: react},
	})
	if len(items) != 3 {
		t.Fatalf("got %d items: %+v", len(items), items)
	}
	for _, it := range items {
		if it.Category != "Calculators" {
			t.Errorf("category %q", it.Category)
		}
	}
	found := false
	for _, it := range items {
		if it.AppID == "calc-react" && it.ScriptModule != "/ui/calc-react.js" {
			t.Fatalf("expected scriptModule on mounted nav item, got %q", it.ScriptModule)
		}
		if it.AppID == "calc-react-east" && it.Label == "East — React Calculator" {
			found = true
		}
	}
	if !found {
		t.Fatal("nav_label_override not applied")
	}
}

func TestMergeNavLabelOverridePrefixSuffixBothAndHTML(t *testing.T) {
	doc := &Document{
		DefaultUIMode: "server-rendered",
		Navigation: []NavItem{
			{Category: "Voice", Label: "Phones", Path: "/", Order: 10},
			{Category: "Voice", Label: "Folder", Menu: "Folder", Order: 11},
		},
	}
	cases := []struct {
		override string
		wantHTML string
		wantText string
	}{
		{"", "Phones", "Phones"},
		{"RC East — {label}", "RC East — Phones", "RC East — Phones"},
		{"{label} (dev)", "Phones (dev)", "Phones (dev)"},
		{"East {label} west", "East Phones west", "East Phones west"},
		{`{label}<sup style="color: red;">dev</sup>`, `Phones<sup style="color: red">dev</sup>`, "Phonesdev"},
		{"Directory", "Directory", "Directory"},
	}
	for _, tc := range cases {
		items := MergeNav([]AppSnapshot{{ID: "rc", Enabled: true, NavLabelOverride: tc.override, Doc: doc}})
		var page, menu *MergedNavItem
		for i := range items {
			if items[i].IsMenu() {
				menu = &items[i]
			} else {
				page = &items[i]
			}
		}
		if page == nil {
			t.Fatalf("override %q: missing page", tc.override)
		}
		if page.Label != tc.wantHTML {
			t.Errorf("override %q: label=%q want %q", tc.override, page.Label, tc.wantHTML)
		}
		if page.LabelText != tc.wantText {
			t.Errorf("override %q: label_text=%q want %q", tc.override, page.LabelText, tc.wantText)
		}
		if menu == nil || menu.Label != "Folder" {
			t.Errorf("override %q: menu label should stay unchanged, got %+v", tc.override, menu)
		}
	}
}

func TestMergeNavResolvesPerPageScriptModule(t *testing.T) {
	doc := &Document{
		DefaultUIMode:       "server-rendered",
		DefaultScriptModule: "/ui/default.js",
		Navigation: []NavItem{
			{Category: "Ops", Label: "Home", Path: "/", UIMode: "mounted", Order: 10},
			{Category: "Ops", Label: "Other", Path: "/other", UIMode: "mounted", ScriptModule: "/ui/other.js", Order: 11},
			{Category: "Ops", Label: "Legacy", Path: "/legacy", Order: 12},
		},
	}
	items := MergeNav([]AppSnapshot{{ID: "ops", Enabled: true, Doc: doc}})
	got := map[string]MergedNavItem{}
	for _, it := range items {
		got[it.Label] = it
	}
	if got["Home"].UIMode != "mounted" || got["Home"].ScriptModule != "/ui/default.js" {
		t.Fatalf("home=%+v", got["Home"])
	}
	if got["Other"].UIMode != "mounted" || got["Other"].ScriptModule != "/ui/other.js" {
		t.Fatalf("other=%+v", got["Other"])
	}
	if got["Legacy"].UIMode != "server-rendered" || got["Legacy"].ScriptModule != "" {
		t.Fatalf("legacy=%+v", got["Legacy"])
	}
}

func TestParseDocumentDropsMountedPageWithoutModule(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"x","defaultUIMode":"mounted","navigation":[{"category":"Ops","label":"Home","path":"/"},{"category":"Ops","label":"Ready","path":"/ready","scriptModule":"/ui/ready.js"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Navigation) != 1 || doc.Navigation[0].Label != "Ready" || doc.Navigation[0].ScriptModule != "/ui/ready.js" {
		t.Fatalf("navigation=%+v", doc.Navigation)
	}
	if doc.DefaultScriptModule != "" {
		t.Fatalf("defaultScriptModule=%q", doc.DefaultScriptModule)
	}
}

func TestParseDocumentRejectsUnknownUIMode(t *testing.T) {
	_, err := ParseDocument([]byte(`{"name":"x","defaultUIMode":"weird"}`))
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "unknown defaultUIMode") || !strings.Contains(msg, "mounted") || !strings.Contains(msg, "server-rendered") || !strings.Contains(msg, "api-only") {
		t.Fatalf("error should name valid UI Mode values, got %q", msg)
	}
}

func TestParseDocumentRejectsFederatedUIMode(t *testing.T) {
	_, err := ParseDocument([]byte(`{"name":"x","defaultUIMode":"federated"}`))
	if err == nil {
		t.Fatal("expected federated UI Mode to be rejected")
	}
	if !strings.Contains(err.Error(), "mounted") {
		t.Fatalf("error should mention mounted, got %q", err.Error())
	}
}

func TestParseDocumentAcceptsMountedUIMode(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"x","defaultUIMode":"mounted","defaultScriptModule":"/ui/x.js"}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.DefaultUIMode != UIModeMounted {
		t.Fatalf("defaultUIMode=%q", doc.DefaultUIMode)
	}
}

func TestParseDocumentIgnoresDeprecatedAliases(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"x","uiMode":"mounted","defaultScriptModule":"/ui/x.js","nav":[{"category":"Ops","label":"Home","path":"/"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.DefaultUIMode != UIModeServerRendered {
		t.Fatalf("defaultUIMode=%q, want omitted alias to leave the server-rendered default", doc.DefaultUIMode)
	}
	if len(doc.Navigation) != 0 {
		t.Fatalf("navigation=%v, want nav alias ignored", doc.Navigation)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	if _, ok := stored["nav"]; ok {
		t.Fatalf("stored document still has nav: %s", raw)
	}
	if _, ok := stored["uiMode"]; ok {
		t.Fatalf("stored document still has top-level uiMode: %s", raw)
	}
}

func TestParseDocumentMinimalDefaults(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"Foo"}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.DefaultUIMode != UIModeServerRendered {
		t.Fatalf("defaultUIMode=%q", doc.DefaultUIMode)
	}
	if len(doc.Navigation) != 0 {
		t.Fatalf("navigation=%v", doc.Navigation)
	}
	if len(doc.Roles) != 0 {
		t.Fatalf("roles=%v", doc.Roles)
	}
	if len(doc.Permissions) != 1 || doc.Permissions[0].Path != "/Routes/{app-id}/*" {
		t.Fatalf("permissions=%v", doc.Permissions)
	}
}

func TestParseDocumentIgnoresRoutes(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"Legacy","routes":[{"path":"/*","methods":["GET"],"requires":"/Routes/{app-id}/App","scripts":true}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "Legacy" {
		t.Fatalf("name=%q", doc.Name)
	}
}

func TestParseDocumentAcceptsSubMenuAndMenuAttach(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"name":"Books","navigation":[
		{"category":"Finance","label":"Accounting","menu":"Accounting"},
		{"category":"Finance","label":"Reports","menu":"Accounting/Reports"},
		{"category":"Finance","label":"Ledger","path":"/ledger","menu":"Accounting"},
		{"category":"Finance","label":"Monthly","path":"/monthly","menu":"Accounting/Reports"}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Navigation) != 4 {
		t.Fatalf("navigation=%d", len(doc.Navigation))
	}
	if !doc.Navigation[0].IsMenu() || doc.Navigation[0].Menu != "Accounting" {
		t.Fatalf("sub-menu=%+v", doc.Navigation[0])
	}
	if doc.Navigation[2].Menu != "Accounting" || doc.Navigation[2].Path != "/ledger" {
		t.Fatalf("page attach=%+v", doc.Navigation[2])
	}
}

func TestParseDocumentRejectsNavWithoutPathOrMenu(t *testing.T) {
	_, err := ParseDocument([]byte(`{"name":"Books","navigation":[{"category":"Finance","label":"Broken"}]}`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMergeNavAttachesSharedSubMenuAndFallsBackUnmatched(t *testing.T) {
	books := &Document{
		DefaultUIMode: "server-rendered",
		Navigation: []NavItem{
			{Category: "Finance", Label: "Accounting", Menu: "Accounting", Order: 10},
			{Category: "Finance", Label: "Reports", Menu: "Accounting/Reports", Order: 11},
			{Category: "Finance", Label: "Ledger", Path: "/ledger", Menu: "Accounting", Order: 12},
		},
	}
	payroll := &Document{
		DefaultUIMode: "server-rendered",
		Navigation: []NavItem{
			{Category: "Finance", Label: "Monthly", Path: "/monthly", Menu: "Accounting/Reports", Order: 20},
			{Category: "Finance", Label: "Orphan", Path: "/orphan", Menu: "Missing/Path", Order: 21},
			{Category: "Finance", Label: "Empty Folder", Menu: "EmptyFolder", Order: 22},
		},
	}
	items := MergeNav([]AppSnapshot{
		{ID: "books", Enabled: true, Doc: books},
		{ID: "payroll", Enabled: true, Doc: payroll},
	})
	byLabel := map[string]MergedNavItem{}
	for _, it := range items {
		byLabel[it.Label] = it
	}
	if !byLabel["Accounting"].IsMenu() || byLabel["Accounting"].Menu != "Accounting" {
		t.Fatalf("Accounting menu=%+v", byLabel["Accounting"])
	}
	if byLabel["Ledger"].Menu != "Accounting" {
		t.Fatalf("Ledger menu=%q", byLabel["Ledger"].Menu)
	}
	if byLabel["Monthly"].Menu != "Accounting/Reports" {
		t.Fatalf("Monthly menu=%q", byLabel["Monthly"].Menu)
	}
	if byLabel["Orphan"].Menu != "" {
		t.Fatalf("unmatched menu should fall back to category, got %q", byLabel["Orphan"].Menu)
	}
	if !byLabel["Empty Folder"].IsMenu() {
		t.Fatal("empty sub-menu should still be merged before visibility filtering")
	}

	visible := FilterVisibleNav(items, func(it MergedNavItem) bool {
		return it.Label != "Monthly"
	})
	got := map[string]bool{}
	for _, it := range visible {
		got[it.Label] = true
	}
	if !got["Accounting"] || !got["Ledger"] || !got["Orphan"] {
		t.Fatalf("visible=%v", got)
	}
	if got["Monthly"] {
		t.Fatal("hidden page should stay hidden")
	}
	if got["Reports"] {
		t.Fatal("sub-menu with no visible children should be hidden")
	}
	if got["Empty Folder"] {
		t.Fatal("empty sub-menu should be hidden")
	}
}

func TestExpandRequiredPermissionAllowsDomainPaths(t *testing.T) {
	raw := ExpandAppIDRaw([]byte(`{"name":"Nav","permissions":["/Accounting"],"navigation":[{"category":"Demo","label":"Books","path":"/books","requiredPermission":"/Accounting/*"},{"category":"Demo","label":"Ext","path":"/ext","requiredPermission":"/Extensions/{app-id}/*"}]}`), "billing")
	doc, err := ParseDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateResolvedPaths(doc); err != nil {
		t.Fatal(err)
	}
	if doc.Navigation[0].RequiredPermission != "/Accounting/*" {
		t.Fatalf("domain requiredPermission=%q", doc.Navigation[0].RequiredPermission)
	}
	if doc.Navigation[1].RequiredPermission != "/Extensions/billing/*" {
		t.Fatalf("expanded requiredPermission=%q", doc.Navigation[1].RequiredPermission)
	}
}

func TestExpandAcceptsSuggestedForeignRoutesPermission(t *testing.T) {
	raw := ExpandAppIDRaw([]byte(`{
		"name":"Suggest",
		"navigation":[{"category":"Demo","label":"Home","path":"/","requiredPermission":"/Routes/other-app/Foo"}],
		"permissions":["/Routes/other-app/Foo"],
		"roles":[{"roleId":"viewer","name":"Viewer","permissions":["/Routes/other-app/Foo"]}]
	}`), "billing")
	doc, err := ParseDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateResolvedPaths(doc); err != nil {
		t.Fatal(err)
	}
	if doc.Navigation[0].RequiredPermission != "/Routes/other-app/Foo" {
		t.Fatalf("requiredPermission=%q", doc.Navigation[0].RequiredPermission)
	}
	if len(doc.Permissions) != 1 || doc.Permissions[0].Path != "/Routes/other-app/Foo" {
		t.Fatalf("permissions=%+v", doc.Permissions)
	}
	if len(doc.Roles) != 1 || doc.Roles[0].Permissions[0] != "/Routes/other-app/Foo" {
		t.Fatalf("roles=%+v", doc.Roles)
	}
}
