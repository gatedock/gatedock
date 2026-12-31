package iam

import (
	"strings"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestComputedBuiltInMembership(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", DisplayName: "Alice", Status: store.PrincipalActive},
			{ID: "sa1", Type: store.PrincipalService, Slug: "bot", DisplayName: "Bot", Status: store.PrincipalActive},
			{ID: "iam", Type: store.PrincipalApp, Slug: "iam", DisplayName: "iam", Status: store.PrincipalActive},
			{ID: BuiltInAnonymousID, Type: store.PrincipalRole, Slug: BuiltInAnonymousSlug, DisplayName: BuiltInAnonymousLabel, Status: store.PrincipalActive, ManagedBy: ManagedBySystem},
			{ID: BuiltInAuthenticatedID, Type: store.PrincipalRole, Slug: BuiltInAuthenticatedSlug, DisplayName: BuiltInAuthenticatedLabel, Status: store.PrincipalActive, ManagedBy: ManagedBySystem},
		},
		nil,
		[]store.Grant{
			{ID: "g-anon", PrincipalID: BuiltInAnonymousID, Path: "/Routes/public/Home"},
			{ID: "g-auth", PrincipalID: BuiltInAuthenticatedID, Path: "/Routes/intranet/Home"},
		},
		nil, nil, now,
	)

	if snap.AnonymousRoleID() != BuiltInAnonymousID || snap.AuthenticatedRoleID() != BuiltInAuthenticatedID {
		t.Fatalf("built-in ids anon=%s auth=%s", snap.AnonymousRoleID(), snap.AuthenticatedRoleID())
	}
	if !snap.Allows(BuiltInAnonymousID, "/Routes/public/Home") {
		t.Fatal("anonymous role should hold its grant")
	}
	if snap.Allows(BuiltInAnonymousID, "/Routes/intranet/Home") {
		t.Fatal("anonymous role must not receive Authenticated grants")
	}
	if !snap.Allows("u1", "/Routes/public/Home") || !snap.Allows("u1", "/Routes/intranet/Home") {
		t.Fatal("signed-in user should inherit Anonymous and Authenticated grants")
	}
	if !snap.Allows("sa1", "/Routes/intranet/Home") || !snap.Allows("sa1", "/Routes/public/Home") {
		t.Fatal("service account should count as Authenticated and inherit Anonymous")
	}
	if !snap.Allows("iam", "/Routes/intranet/Home") || !snap.Allows("iam", "/Routes/public/Home") {
		t.Fatal("app should count as Authenticated and inherit Anonymous")
	}

	edges, err := listComputed(snap, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 2 {
		t.Fatalf("computed edges=%d", len(edges))
	}

	ex := snap.Explain("u1", "/Routes/intranet/Home")
	if !ex.Allowed {
		t.Fatalf("explain: %+v", ex)
	}
	holders := reasonsFromExplain(ex, "/Routes/intranet/Home")
	if len(holders) == 0 || holders[0].Summary != "via built-in role Authenticated" {
		t.Fatalf("summary=%+v", holders)
	}

	anonGrants := snap.EffectiveGrants(BuiltInAnonymousID)
	if len(anonGrants) != 1 || anonGrants[0].Path != "/Routes/public/Home" {
		t.Fatalf("anonymous effective=%+v", anonGrants)
	}
	userGrants := snap.EffectiveGrants("u1")
	foundAnon, foundAuth := false, false
	for _, g := range userGrants {
		if g.Path == "/Routes/public/Home" && g.InheritedFrom == "built-in role:Anonymous" {
			foundAnon = true
		}
		if g.Path == "/Routes/intranet/Home" && g.InheritedFrom == "built-in role:Authenticated" {
			foundAuth = true
		}
	}
	if !foundAnon || !foundAuth {
		t.Fatalf("user effective grants=%+v", userGrants)
	}
}

func TestBuiltInRoleInheritsCustomRole(t *testing.T) {
	now := time.Now().UTC()
	snap := BuildSnapshot(1,
		[]store.Principal{
			{ID: "u1", Type: store.PrincipalUser, Slug: "alice", DisplayName: "Alice", Status: store.PrincipalActive},
			{ID: "rol_helpdesk", Type: store.PrincipalRole, Slug: "helpdesk", DisplayName: "Helpdesk", Status: store.PrincipalActive},
			{ID: BuiltInAnonymousID, Type: store.PrincipalRole, Slug: BuiltInAnonymousSlug, DisplayName: BuiltInAnonymousLabel, Status: store.PrincipalActive, ManagedBy: ManagedBySystem},
			{ID: BuiltInAuthenticatedID, Type: store.PrincipalRole, Slug: BuiltInAuthenticatedSlug, DisplayName: BuiltInAuthenticatedLabel, Status: store.PrincipalActive, ManagedBy: ManagedBySystem},
		},
		[]store.PrincipalEdge{
			{ID: "e-auth-helpdesk", SubjectID: BuiltInAuthenticatedID, InheritsFromID: "rol_helpdesk", Source: store.EdgeSourceManual},
			{ID: "e-anon-helpdesk", SubjectID: BuiltInAnonymousID, InheritsFromID: "rol_helpdesk", Source: store.EdgeSourceManual},
		},
		[]store.Grant{
			{ID: "g-helpdesk", PrincipalID: "rol_helpdesk", Path: "/Routes/fixture-mounted/Use"},
		},
		nil, nil, now,
	)

	if !snap.Allows(BuiltInAuthenticatedID, "/Routes/fixture-mounted/Use") {
		t.Fatal("Authenticated should inherit Helpdesk grants")
	}
	if !snap.Allows(BuiltInAnonymousID, "/Routes/fixture-mounted/Use") {
		t.Fatal("Anonymous should inherit Helpdesk grants")
	}
	if !snap.Allows("u1", "/Routes/fixture-mounted/Use") {
		t.Fatal("signed-in user should receive Authenticated inherited grants")
	}

	ex := snap.Explain("u1", "/Routes/fixture-mounted/Use")
	if !ex.Allowed {
		t.Fatalf("explain: %+v", ex)
	}
	holders := reasonsFromExplain(ex, "/Routes/fixture-mounted/Use")
	found := false
	for _, h := range holders {
		if h.Summary == "via built-in role Authenticated → role Helpdesk" ||
			h.Summary == "via built-in role Anonymous → role Helpdesk" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected built-in inheritance chain, got %+v", holders)
	}

	anonEx := snap.Explain(BuiltInAnonymousID, "/Routes/fixture-mounted/Use")
	anonReasons := reasonsFromExplain(anonEx, "/Routes/fixture-mounted/Use")
	if len(anonReasons) == 0 || !strings.Contains(anonReasons[0].Summary, "role Helpdesk") {
		t.Fatalf("anonymous role explain=%+v", anonReasons)
	}
}

func listComputed(snap *PolicySnapshot, subject string) ([]store.PrincipalEdge, error) {
	var out []store.PrincipalEdge
	for _, e := range snap.Edges[subject] {
		if e.Source == EdgeSourceComputed {
			out = append(out, e)
		}
	}
	return out, nil
}
