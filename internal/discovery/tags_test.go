package discovery

import (
	"encoding/json"
	"testing"
)

func TestNavTagInheritanceAndOverride(t *testing.T) {
	doc, err := ParseDocument([]byte(`{
		"name": "Desk",
		"tags": ["ops", "self-serv"],
		"navigation": [
			{"category": "Work", "label": "Inherited", "path": "/"},
			{"category": "Work", "label": "Ops only", "path": "/ops", "tags": ["ops"]},
			{"category": "Work", "label": "Untagged", "path": "/plain", "tags": []}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := ResolvedNavTags(doc, doc.Navigation[0]); len(got) != 2 || got[0] != "ops" || got[1] != "self-serv" {
		t.Fatalf("inherited tags=%v", got)
	}
	if got := ResolvedNavTags(doc, doc.Navigation[1]); len(got) != 1 || got[0] != "ops" {
		t.Fatalf("override tags=%v", got)
	}
	if got := ResolvedNavTags(doc, doc.Navigation[2]); len(got) != 0 {
		t.Fatalf("empty override tags=%v", got)
	}

	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := ResolvedNavTags(again, again.Navigation[2]); len(got) != 0 {
		t.Fatalf("empty override lost after reload: %v", got)
	}
}

func TestInvalidNavTagsAreDropped(t *testing.T) {
	doc, err := ParseDocument([]byte(`{
		"name": "Desk",
		"tags": ["ops", "Not Valid", ""],
		"navigation": [
			{"category": "Work", "label": "Home", "path": "/", "tags": ["self-serv", "BAD"]}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Tags) != 1 || doc.Tags[0] != "ops" {
		t.Fatalf("document tags=%v", doc.Tags)
	}
	if got := ResolvedNavTags(doc, doc.Navigation[0]); len(got) != 1 || got[0] != "self-serv" {
		t.Fatalf("entry tags=%v", got)
	}
}

func TestFilterNavByTagsHidesUntaggedAndEmptyMenus(t *testing.T) {
	items := []MergedNavItem{
		{AppID: "desk", Category: "Work", Label: "Folder", Menu: "Folder", Kind: "menu"},
		{AppID: "desk", Category: "Work", Label: "Ops", Path: "/ops", Menu: "Folder", Tags: []string{"ops"}},
		{AppID: "desk", Category: "Work", Label: "Plain", Path: "/plain"},
		{AppID: "desk", Category: "Work", Label: "Self", Path: "/self", Tags: []string{"self-serv"}},
	}
	ops := FilterNavByTags(items, []string{"ops"}, nil)
	labels := map[string]bool{}
	for _, it := range ops {
		labels[it.Label] = true
	}
	if !labels["Ops"] || labels["Folder"] {
		t.Fatalf("ops filter=%+v", ops)
	}
	if labels["Plain"] || labels["Self"] {
		t.Fatalf("ops filter leaked %+v", ops)
	}

	self := FilterNavByTags(items, []string{"self-serv"}, nil)
	labels = map[string]bool{}
	for _, it := range self {
		labels[it.Label] = true
	}
	if !labels["Self"] {
		t.Fatalf("self-serv filter=%+v", self)
	}
	if labels["Folder"] || labels["Ops"] || labels["Plain"] {
		t.Fatalf("empty menu stayed visible: %+v", self)
	}

	all := FilterNavByTags(items, nil, nil)
	if len(all) != len(items) {
		t.Fatalf("no filter changed nav: %+v", all)
	}
}

func TestFilterNavIncludeExcludeCombos(t *testing.T) {
	items := []MergedNavItem{
		{AppID: "desk", Category: "Work", Label: "Folder", Menu: "Folder", Kind: "menu", Tags: []string{"ops"}},
		{AppID: "desk", Category: "Work", Label: "Nested", Menu: "Folder/Nested", Kind: "menu", Tags: []string{"self-serv"}},
		{AppID: "desk", Category: "Work", Label: "Ops", Path: "/ops", Menu: "Folder", Tags: []string{"ops"}},
		{AppID: "desk", Category: "Work", Label: "Self", Path: "/self", Menu: "Folder/Nested", Tags: []string{"self-serv"}},
		{AppID: "desk", Category: "Work", Label: "Both", Path: "/both", Tags: []string{"ops", "self-serv"}},
		{AppID: "desk", Category: "Work", Label: "Plain", Path: "/plain"},
	}
	labels := func(got []MergedNavItem) map[string]bool {
		out := map[string]bool{}
		for _, it := range got {
			out[it.Label] = true
		}
		return out
	}
	assertHas := func(t *testing.T, got map[string]bool, want ...string) {
		t.Helper()
		for _, label := range want {
			if !got[label] {
				t.Fatalf("missing %s in %+v", label, got)
			}
		}
	}
	assertLacks := func(t *testing.T, got map[string]bool, want ...string) {
		t.Helper()
		for _, label := range want {
			if got[label] {
				t.Fatalf("kept %s in %+v", label, got)
			}
		}
	}

	none := labels(FilterNavByTags(items, nil, nil))
	assertHas(t, none, "Folder", "Nested", "Ops", "Self", "Both", "Plain")

	includeOnly := labels(FilterNavByTags(items, []string{"ops"}, nil))
	assertHas(t, includeOnly, "Folder", "Ops", "Both")
	assertLacks(t, includeOnly, "Nested", "Self", "Plain")

	excludeOnly := labels(FilterNavByTags(items, nil, []string{"self-serv"}))
	assertHas(t, excludeOnly, "Folder", "Ops", "Plain")
	assertLacks(t, excludeOnly, "Nested", "Self", "Both")

	both := labels(FilterNavByTags(items, []string{"ops"}, []string{"self-serv"}))
	assertHas(t, both, "Folder", "Ops")
	assertLacks(t, both, "Nested", "Self", "Both", "Plain")

	emptyParent := labels(FilterNavByTags(items, []string{"missing"}, nil))
	if len(emptyParent) != 0 {
		t.Fatalf("empty parents stayed: %+v", emptyParent)
	}
}
