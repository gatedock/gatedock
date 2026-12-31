package iam

import (
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

func TestProviderIndexSoleSharedWildcardAndOrphan(t *testing.T) {
	idx := NewProviderIndex([]CatalogProvider{
		{AppID: "books", Enabled: true, Paths: []string{"/Accounting/800101", "/Routes/books"}},
		{AppID: "ledger", Enabled: true, Paths: []string{"/Accounting/800101", "/Ledger/1"}},
	})
	if !idx.SolelyProvidedBy("/Routes/books", "books") {
		t.Fatal("route leaf should be solely provided by books")
	}
	if idx.SolelyProvidedBy("/Accounting/800101", "books") {
		t.Fatal("shared accounting leaf is not solely provided")
	}
	if idx.SolelyProvidedBy("/Accounting/*", "books") || idx.SolelyProvidedBy("/*", "books") {
		t.Fatal("wildcards are never tied to an app")
	}
	if !idx.Orphaned("/Missing/1") {
		t.Fatal("unknown path should be orphaned")
	}
	if idx.Orphaned("/Accounting/*") {
		t.Fatal("wildcard grants are not orphaned")
	}
}

func TestFilterInactiveGrantsDisableSharedWildcardAndRestore(t *testing.T) {
	now := time.Now().UTC()
	principals := []store.Principal{
		{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Status: store.PrincipalActive},
	}
	grants := []store.Grant{
		{ID: "sole", PrincipalID: "u1", Path: "/Routes/books"},
		{ID: "shared", PrincipalID: "u1", Path: "/Accounting/800101"},
		{ID: "wild", PrincipalID: "u1", Path: "/Accounting/*"},
	}
	appsEnabled := []CatalogProvider{
		{AppID: "books", Enabled: true, Paths: []string{"/Routes/books", "/Accounting/800101"}},
		{AppID: "ledger", Enabled: true, Paths: []string{"/Accounting/800101"}},
	}
	appsDisabled := []CatalogProvider{
		{AppID: "books", Enabled: false, Paths: []string{"/Routes/books", "/Accounting/800101"}},
		{AppID: "ledger", Enabled: true, Paths: []string{"/Accounting/800101"}},
	}

	enabledIdx := NewProviderIndex(appsEnabled)
	snap := BuildSnapshot(1, principals, nil, FilterInactiveGrants(grants, enabledIdx), nil, nil, now)
	if !snap.Allows("u1", "/Routes/books") || !snap.Allows("u1", "/Accounting/800101") {
		t.Fatal("enabled providers should keep grants")
	}

	disabledIdx := NewProviderIndex(appsDisabled)
	filtered := FilterInactiveGrants(grants, disabledIdx)
	snap = BuildSnapshot(2, principals, nil, filtered, nil, nil, now)
	if snap.Allows("u1", "/Routes/books") {
		t.Fatal("sole-provider disable should exclude the grant")
	}
	if !snap.Allows("u1", "/Accounting/800101") {
		t.Fatal("shared provider should keep the grant")
	}
	if !snap.Allows("u1", "/Accounting/999") {
		t.Fatal("wildcard grant should stay active")
	}
	status, note := disabledIdx.GrantStatus("/Routes/books")
	if status != GrantStatusInactive || note != GrantNoteProviderDisabled {
		t.Fatalf("inactive status: %s %s", status, note)
	}

	restored := FilterInactiveGrants(grants, enabledIdx)
	snap = BuildSnapshot(3, principals, nil, restored, nil, nil, now)
	if !snap.Allows("u1", "/Routes/books") {
		t.Fatal("re-enable should restore the sole-provider grant")
	}
}

func TestDisabledAppManagedRolesExcludedUntilReenabled(t *testing.T) {
	now := time.Now().UTC()
	principals := []store.Principal{
		{ID: "u1", Type: store.PrincipalUser, Slug: "alice", Status: store.PrincipalActive},
		{ID: "r1", Type: store.PrincipalRole, Slug: "books:viewer", DisplayName: "Books Viewer", Status: store.PrincipalActive, ManagedBy: "books"},
		{ID: "custom", Type: store.PrincipalRole, Slug: "helpdesk", DisplayName: "Helpdesk", Status: store.PrincipalActive},
	}
	edges := []store.PrincipalEdge{
		{SubjectID: "u1", InheritsFromID: "r1", Source: store.EdgeSourceManual},
		{SubjectID: "custom", InheritsFromID: "r1", Source: store.EdgeSourceManual},
	}
	grants := []store.Grant{
		{ID: "role-shared", PrincipalID: "r1", Path: "/Accounting/800101"},
		{ID: "role-route", PrincipalID: "r1", Path: "/Routes/books"},
	}
	appsEnabled := []store.DockedApp{
		{ID: "books", Enabled: true, PermissionsJSON: `["/Routes/books","/Accounting/800101"]`},
		{ID: "ledger", Enabled: true, PermissionsJSON: `["/Accounting/800101"]`},
	}
	appsDisabled := []store.DockedApp{
		{ID: "books", Enabled: false, PermissionsJSON: `["/Routes/books","/Accounting/800101"]`},
		{ID: "ledger", Enabled: true, PermissionsJSON: `["/Accounting/800101"]`},
	}

	enabled := BuildSnapshot(1, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(FilterInactiveGrants(grants, ProvidersFromApps(appsEnabled)), principals, appsEnabled),
		appsEnabled, nil, now)
	if !enabled.Allows("u1", "/Accounting/800101") || !enabled.Allows("custom", "/Routes/books") {
		t.Fatal("enabled app-managed role should grant assigned and inheriting principals")
	}

	disabled := BuildSnapshot(2, SnapshotPrincipals(principals, appsDisabled), edges,
		FilterInactiveManagedRoleGrants(FilterInactiveGrants(grants, ProvidersFromApps(appsDisabled)), principals, appsDisabled),
		appsDisabled, nil, now)
	if disabled.Allows("u1", "/Accounting/800101") || disabled.Allows("u1", "/Routes/books") {
		t.Fatal("disabled app-managed role should grant nothing to assignees")
	}
	if disabled.Allows("custom", "/Accounting/800101") || disabled.Allows("r1", "/Accounting/800101") {
		t.Fatal("disabled app-managed role should grant nothing to inheriting roles")
	}
	if principals[1].Status != store.PrincipalActive {
		t.Fatal("stored managed role status must stay unchanged")
	}

	restored := BuildSnapshot(3, SnapshotPrincipals(principals, appsEnabled), edges,
		FilterInactiveManagedRoleGrants(FilterInactiveGrants(grants, ProvidersFromApps(appsEnabled)), principals, appsEnabled),
		appsEnabled, nil, now)
	if !restored.Allows("u1", "/Accounting/800101") || !restored.Allows("custom", "/Routes/books") {
		t.Fatal("re-enable should restore the app-managed role")
	}
}

func TestSoleProvidedGrantsSkipWildcardsSharedAndManagedRoles(t *testing.T) {
	idx := NewProviderIndex([]CatalogProvider{
		{AppID: "books", Enabled: true, Paths: []string{"/Routes/books", "/Accounting/800101"}},
		{AppID: "ledger", Enabled: false, Paths: []string{"/Accounting/800101"}},
	})
	principals := map[string]store.Principal{
		"u1": {ID: "u1", Type: store.PrincipalUser, ManagedBy: ""},
		"r1": {ID: "r1", Type: store.PrincipalRole, ManagedBy: "books"},
		"r2": {ID: "r2", Type: store.PrincipalRole, ManagedBy: ""},
	}
	grants := []store.Grant{
		{ID: "g1", PrincipalID: "u1", Path: "/Routes/books"},
		{ID: "g2", PrincipalID: "u1", Path: "/Accounting/800101"},
		{ID: "g3", PrincipalID: "u1", Path: "/Routes/books/*"},
		{ID: "g4", PrincipalID: "r1", Path: "/Routes/books"},
		{ID: "g5", PrincipalID: "r2", Path: "/Routes/books"},
	}
	got := SoleProvidedGrants(grants, principals, idx, "books")
	if len(got) != 2 {
		t.Fatalf("sole grants: %+v", got)
	}
	if got[0].ID != "g1" || got[1].ID != "g5" {
		t.Fatalf("unexpected sole grants: %+v", got)
	}
}
