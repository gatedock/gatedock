package iam

import (
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestTransitiveRoleToRoleInheritance(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", DisplayName: "Alice", Status: store.PrincipalActive},
			{ID: "custom", Type: store.PrincipalRole, Slug: "helpdesk-tier-1", DisplayName: "Helpdesk Tier 1", Status: store.PrincipalActive},
			{ID: "appA", Type: store.PrincipalRole, Slug: "app-a:viewer", DisplayName: "App A Viewer", Status: store.PrincipalActive, ManagedBy: "app-a"},
			{ID: "appB", Type: store.PrincipalRole, Slug: "app-b:viewer", DisplayName: "App B Viewer", Status: store.PrincipalActive, ManagedBy: "app-b"},
			{ID: "mid", Type: store.PrincipalRole, Slug: "mid", DisplayName: "Mid", Status: store.PrincipalActive},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u1", InheritsFromID: "custom", Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "custom", InheritsFromID: "mid", Source: store.EdgeSourceManual},
			{ID: "e3", SubjectID: "mid", InheritsFromID: "appA", Source: store.EdgeSourceManual},
			{ID: "e4", SubjectID: "custom", InheritsFromID: "appB", Source: store.EdgeSourceManual},
		},
		[]store.Grant{
			{ID: "g1", PrincipalID: "appA", Path: "/Routes/app-a/Use"},
			{ID: "g2", PrincipalID: "appB", Path: "/Routes/app-b/Use"},
			{ID: "g3", PrincipalID: "custom", Path: "/Accounting/1"},
		},
		nil, nil, now,
	)
	if !snap.Allows("u1", "/Routes/app-a/Use") {
		t.Fatal("expected grant through custom -> mid -> app-a:viewer")
	}
	if !snap.Allows("u1", "/Routes/app-b/Use") {
		t.Fatal("expected grant through custom -> app-b:viewer")
	}
	if !snap.Allows("u1", "/Accounting/1") {
		t.Fatal("expected custom role direct grant")
	}
	ex := snap.Explain("u1", "/Routes/app-a/Use")
	if !ex.Allowed || len(ex.Chains) == 0 {
		t.Fatalf("explain: %+v", ex)
	}
	chain := ex.Chains[0]
	if len(chain) < 5 {
		t.Fatalf("expected user -> custom -> mid -> app role -> grant, got %+v", chain)
	}
	eff := snap.EffectiveGrants("custom")
	foundInherited := false
	for _, g := range eff {
		if g.Path == "/Routes/app-a/Use" && g.Inherited {
			foundInherited = true
		}
	}
	if !foundInherited {
		t.Fatalf("custom role effective grants missing inherited app-a grant: %+v", eff)
	}
}

func TestRoleInheritanceCycleSafeVisited(t *testing.T) {
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u", Type: store.PrincipalUser, Slug: "u", Status: store.PrincipalActive},
			{ID: "a", Type: store.PrincipalRole, Slug: "a", Status: store.PrincipalActive},
			{ID: "b", Type: store.PrincipalRole, Slug: "b", Status: store.PrincipalActive},
			{ID: "c", Type: store.PrincipalRole, Slug: "c", Status: store.PrincipalActive},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u", InheritsFromID: "a", Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "a", InheritsFromID: "b", Source: store.EdgeSourceManual},
			{ID: "e3", SubjectID: "b", InheritsFromID: "c", Source: store.EdgeSourceManual},
			{ID: "e4", SubjectID: "c", InheritsFromID: "a", Source: store.EdgeSourceManual},
		},
		[]store.Grant{{ID: "g", PrincipalID: "c", Path: "/Routes/iam/*"}},
		nil, nil, time.Now().UTC(),
	)
	if !snap.Allows("u", "/Routes/iam/users") {
		t.Fatal("cycle-safe walk should still find grant")
	}
	ex := snap.Explain("u", "/Routes/iam/users")
	if !ex.Allowed {
		t.Fatalf("explain should terminate and allow: %+v", ex)
	}
}
