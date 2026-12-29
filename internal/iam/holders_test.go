package iam

import (
	"context"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestPrincipalsWithPermissionUsesExplain(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", DisplayName: "Alice", Status: store.PrincipalActive},
			{ID: "u3", Type: store.PrincipalUser, Slug: "cara", DisplayName: "Cara", Status: store.PrincipalActive},
			{ID: "g1", Type: store.PrincipalGroup, Slug: "acct", DisplayName: "Accounting", Status: store.PrincipalActive},
			{ID: "r1", Type: store.PrincipalRole, Slug: "ledger", DisplayName: "Ledger", Status: store.PrincipalActive},
			{ID: "custom", Type: store.PrincipalRole, Slug: "helpdesk", DisplayName: "Helpdesk", Status: store.PrincipalActive},
			{ID: "sa1", Type: store.PrincipalService, Slug: "billing-bot", DisplayName: "Billing Bot", Status: store.PrincipalActive},
			{ID: "u2", Type: store.PrincipalUser, Slug: "bob", DisplayName: "Bob", Status: store.PrincipalDisabled},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u1", InheritsFromID: "g1", Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "g1", InheritsFromID: "r1", Source: store.EdgeSourceManual},
			{ID: "e3", SubjectID: "u3", InheritsFromID: "custom", Source: store.EdgeSourceManual},
			{ID: "e4", SubjectID: "custom", InheritsFromID: "r1", Source: store.EdgeSourceManual},
		},
		[]store.Grant{
			{ID: "gw", PrincipalID: "r1", Path: "/Accounting/*"},
			{ID: "gd", PrincipalID: "sa1", Path: "/Accounting/800101"},
			{ID: "gx", PrincipalID: "u2", Path: "/*"},
		},
		nil, nil, now,
	)
	svc := &Service{}
	svc.Engine = NewEngine(nil, 0)
	svc.Engine.Holder.Store(snap)

	holders, err := svc.PrincipalsWithPermission(context.Background(), "/Accounting/800101")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]PermissionHolder{}
	for _, h := range holders {
		byID[h.PrincipalID] = h
	}
	if _, ok := byID["u2"]; ok {
		t.Fatal("disabled user must be omitted")
	}
	alice, ok := byID["u1"]
	if !ok {
		t.Fatalf("alice missing: %+v", holders)
	}
	if len(alice.Reasons) == 0 {
		t.Fatal("alice needs reasons from Explain")
	}
	foundWild, foundGroup, foundRole := false, false, false
	for _, reason := range alice.Reasons {
		if reason.GrantPath != "/Accounting/*" {
			t.Fatalf("alice grant path %q", reason.GrantPath)
		}
		for _, k := range reason.Kinds {
			switch k {
			case "wildcard":
				foundWild = true
			case "group":
				foundGroup = true
			case "role":
				foundRole = true
			}
		}
	}
	if !foundWild || !foundGroup || !foundRole {
		t.Fatalf("alice reasons missing wildcard/group/role: %+v", alice.Reasons)
	}
	cara, ok := byID["u3"]
	if !ok {
		t.Fatal("cara missing")
	}
	foundInherit := false
	for _, reason := range cara.Reasons {
		for _, k := range reason.Kinds {
			if k == "inheritance" {
				foundInherit = true
			}
		}
	}
	if !foundInherit {
		t.Fatalf("cara should show custom role inheritance: %+v", cara.Reasons)
	}
	sa, ok := byID["sa1"]
	if !ok {
		t.Fatal("service account missing")
	}
	if sa.Reasons[0].Kind != "direct" || sa.Reasons[0].GrantPath != "/Accounting/800101" {
		t.Fatalf("service account reason: %+v", sa.Reasons)
	}
	if _, ok := byID["g1"]; !ok {
		t.Fatal("group missing")
	}
	if _, ok := byID["r1"]; !ok {
		t.Fatal("role missing")
	}
}

func TestAssignableCatalogWildcards(t *testing.T) {
	got := AssignableCatalog([]PermissionLeafInput{
		{Path: "/Accounting/800101", Label: "Acct 800101", AppID: "books"},
		{Path: "/Routes/iam/Admin", Label: "IAM Admin", AppID: "iam"},
	})
	want := map[string]bool{
		"/*":                 true,
		"/Accounting/*":      true,
		"/Accounting/800101": true,
		"/Routes/*":          true,
		"/Routes/iam/*":      true,
		"/Routes/iam/Admin":  true,
	}
	for _, p := range got {
		delete(want, p.Path)
	}
	if len(want) != 0 {
		t.Fatalf("missing paths %v in %+v", want, got)
	}
}
