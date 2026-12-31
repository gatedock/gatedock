package iam

import (
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestDisabledAppManagedRolesExcludedUntilReenabled(t *testing.T) {
	now := time.Now().UTC()
	principals := []store.Principal{
		{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Enabled: true},
		{ID: "r1", Type: store.PrincipalRole, Slug: "books:viewer", DisplayName: "Books Viewer", Enabled: true, ManagedBy: "books"},
		{ID: "custom", Type: store.PrincipalRole, Slug: "helpdesk", DisplayName: "Helpdesk", Enabled: true},
	}
	edges := []store.PrincipalEdge{
		{SubjectID: "u1", InheritsFromID: "r1", Source: store.EdgeSourceManual},
		{SubjectID: "custom", InheritsFromID: "r1", Source: store.EdgeSourceManual},
	}
	grants := []store.Grant{
		{ID: "role-shared", PrincipalID: "r1", Path: "/Accounting/800101"},
		{ID: "role-route", PrincipalID: "r1", Path: "/Routes/books"},
		{ID: "direct-route", PrincipalID: "u1", Path: "/Routes/books"},
		{ID: "direct-domain", PrincipalID: "u1", Path: "/Accounting/800101"},
	}
	appsEnabled := []store.DockedApp{{ID: "books", Enabled: true}}
	appsDisabled := []store.DockedApp{{ID: "books", Enabled: false}}

	enabled := BuildSnapshot(1, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsEnabled),
		appsEnabled, nil, now)
	if !enabled.Allows("u1", "/Accounting/800101") || !enabled.Allows("custom", "/Routes/books") {
		t.Fatal("enabled app-managed role should grant assigned and inheriting principals")
	}

	disabled := BuildSnapshot(2, SnapshotPrincipals(principals, appsDisabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsDisabled),
		appsDisabled, nil, now)
	if disabled.Allows("custom", "/Accounting/800101") || disabled.Allows("r1", "/Accounting/800101") {
		t.Fatal("disabled app-managed role should grant nothing to inheriting roles")
	}
	if !disabled.Allows("u1", "/Routes/books") || !disabled.Allows("u1", "/Accounting/800101") {
		t.Fatal("direct grants must stay active while the app is disabled")
	}
	if !principals[1].Enabled {
		t.Fatal("stored managed role enabled must stay unchanged")
	}

	restored := BuildSnapshot(3, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsEnabled),
		appsEnabled, nil, now)
	if !restored.Allows("u1", "/Accounting/800101") || !restored.Allows("custom", "/Routes/books") {
		t.Fatal("re-enable should restore the app-managed role")
	}
}

func TestDisabledAppPrincipalExcludedUntilReenabled(t *testing.T) {
	now := time.Now().UTC()
	principals := []store.Principal{
		{ID: "books", Type: store.PrincipalApp, Slug: "books", Enabled: true},
		{ID: "role", Type: store.PrincipalRole, Slug: "ledger-reader", Enabled: true},
		{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Enabled: true},
	}
	edges := []store.PrincipalEdge{
		{SubjectID: "books", InheritsFromID: "role", Source: store.EdgeSourceManual},
	}
	grants := []store.Grant{
		{ID: "app-direct", PrincipalID: "books", Path: "/Routes/ledger/direct"},
		{ID: "role-grant", PrincipalID: "role", Path: "/Routes/ledger/inherited"},
		{ID: "user-direct", PrincipalID: "u1", Path: "/Routes/books"},
	}
	appsEnabled := []store.DockedApp{{ID: "books", Enabled: true}, {ID: "ledger", Enabled: true}}
	appsDisabled := []store.DockedApp{{ID: "books", Enabled: false}, {ID: "ledger", Enabled: true}}

	enabled := BuildSnapshot(1, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsEnabled),
		appsEnabled, nil, now)
	if !enabled.Allows("books", "/Routes/ledger/direct") || !enabled.Allows("books", "/Routes/ledger/inherited") {
		t.Fatal("enabled app principal should hold direct and inherited grants")
	}

	disabled := BuildSnapshot(2, SnapshotPrincipals(principals, appsDisabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsDisabled),
		appsDisabled, nil, now)
	if disabled.Allows("books", "/Routes/ledger/direct") || disabled.Allows("books", "/Routes/ledger/inherited") {
		t.Fatal("disabled app principal should hold nothing")
	}
	if !disabled.Allows("u1", "/Routes/books") {
		t.Fatal("direct grants on other principals must stay active")
	}
	if !principals[0].Enabled {
		t.Fatal("stored app principal enabled must stay unchanged")
	}

	restored := BuildSnapshot(3, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsEnabled),
		appsEnabled, nil, now)
	if !restored.Allows("books", "/Routes/ledger/direct") || !restored.Allows("books", "/Routes/ledger/inherited") {
		t.Fatal("re-enable should restore the app principal")
	}

	principals[0].Enabled = false
	flagOff := BuildSnapshot(4, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(grants, principals, appsEnabled),
		appsEnabled, nil, now)
	if flagOff.Allows("books", "/Routes/ledger/direct") {
		t.Fatal("app principal requires principals.enabled even when the Docked App is enabled")
	}
}

func TestRoutesGrantForAppSegmentMatch(t *testing.T) {
	if !RoutesGrantForApp("/Routes/ipam", "ipam") {
		t.Fatal("exact /Routes/<app-id> should match")
	}
	if !RoutesGrantForApp("/Routes/ipam/Networks", "ipam") {
		t.Fatal("child path should match")
	}
	if !RoutesGrantForApp("/Routes/ipam/*", "ipam") {
		t.Fatal("wildcard under the app prefix should match")
	}
	if RoutesGrantForApp("/Routes/ipam2", "ipam") || RoutesGrantForApp("/Routes/ipam2/Networks", "ipam") {
		t.Fatal("/Routes/ipam must not match /Routes/ipam2")
	}
	if RoutesGrantForApp("/Accounting/800101", "ipam") || RoutesGrantForApp("/*", "ipam") || RoutesGrantForApp("/Accounting/*", "ipam") {
		t.Fatal("domain paths and other wildcards must not match")
	}
}
