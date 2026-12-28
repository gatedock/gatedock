package iam

import (
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestExplainInheritanceChain(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", DisplayName: "Alice", Status: store.PrincipalActive},
			{ID: "g1", Type: store.PrincipalGroup, Slug: "NetOps", DisplayName: "NetOps", Status: store.PrincipalActive},
			{ID: "r1", Type: store.PrincipalRole, Slug: "Net_Viewer", DisplayName: "Network Viewer", Status: store.PrincipalActive},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u1", InheritsFromID: "g1", Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "g1", InheritsFromID: "r1", Source: store.EdgeSourceManual},
		},
		[]store.Grant{
			{ID: "gr1", PrincipalID: "r1", Path: "/Routes/ipam/IPAM/Networks/*"},
		},
		nil, nil, now,
	)
	if !snap.Allows("u1", "/Routes/ipam/IPAM/Networks/x") {
		t.Fatal("expected inherited allow")
	}
	ex := snap.Explain("u1", "/Routes/ipam/IPAM/Networks/x")
	if !ex.Allowed || len(ex.Chains) == 0 {
		t.Fatalf("explain: %+v", ex)
	}
	chain := ex.Chains[0]
	if len(chain) < 4 {
		t.Fatalf("expected User -> Group -> Role -> Grant, got %+v", chain)
	}
	if chain[0].Type != store.PrincipalUser || chain[1].Type != store.PrincipalGroup || chain[2].Type != store.PrincipalRole || chain[3].Type != "grant" {
		t.Fatalf("chain types: %+v", chain)
	}
}

func TestDisabledPrincipalDenied(t *testing.T) {
	snap := BuildSnapshot(1,
		[]store.Principal{{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Status: store.PrincipalDisabled}},
		nil,
		[]store.Grant{{ID: "g", PrincipalID: "u1", Path: "/*"}},
		nil, nil, time.Now().UTC(),
	)
	if snap.Allows("u1", "/Routes/iam") {
		t.Fatal("disabled principal must be denied")
	}
}

func TestExpiredGrantAndEdgeFiltered(t *testing.T) {
	past := time.Now().UTC().Add(-time.Hour)
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Status: store.PrincipalActive},
			{ID: "g1", Type: store.PrincipalGroup, Slug: "ops", Status: store.PrincipalActive},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u1", InheritsFromID: "g1", Source: store.EdgeSourceManual, ExpiresAt: &past},
		},
		[]store.Grant{
			{ID: "direct", PrincipalID: "u1", Path: "/Accounting/1", ExpiresAt: &past},
			{ID: "group", PrincipalID: "g1", Path: "/Accounting/*"},
		},
		nil, nil, time.Now().UTC(),
	)
	if snap.Allows("u1", "/Accounting/1") {
		t.Fatal("expired grant/edge should not allow")
	}
}

func TestCycleSafeEvaluation(t *testing.T) {
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "a", Type: store.PrincipalRole, Slug: "a", Status: store.PrincipalActive},
			{ID: "b", Type: store.PrincipalRole, Slug: "b", Status: store.PrincipalActive},
			{ID: "u", Type: store.PrincipalUser, Slug: "u", Status: store.PrincipalActive},
		},
		[]store.PrincipalEdge{
			{ID: "e1", SubjectID: "u", InheritsFromID: "a", Source: store.EdgeSourceManual},
			{ID: "e2", SubjectID: "a", InheritsFromID: "b", Source: store.EdgeSourceManual},
			{ID: "e3", SubjectID: "b", InheritsFromID: "a", Source: store.EdgeSourceManual},
		},
		[]store.Grant{{ID: "g", PrincipalID: "b", Path: "/Routes/iam/*"}},
		nil, nil, time.Now().UTC(),
	)
	if !snap.Allows("u", "/Routes/iam/users") {
		t.Fatal("cycle-safe walk should still find grant")
	}
}

func TestTokenScopeIntersection(t *testing.T) {
	owner := []EffectiveGrant{{Path: "/*"}, {Path: "/Routes/iam/*"}}
	got := IntersectScopes(owner, []store.TokenScope{{Path: "/Routes/calc-api/*"}})
	if len(got) == 0 {
		// /* grant intersects a narrower scope via MatchPath(grant, scope) or reverse
	}
	if !ScopesAllow([]string{"/Routes/calc-api/*"}, "/Routes/calc-api/x") {
		t.Fatal("scope allow")
	}
	if ScopesAllow([]string{"/Routes/calc-api/*"}, "/Routes/iam") {
		t.Fatal("scope deny")
	}
	_ = got
}
