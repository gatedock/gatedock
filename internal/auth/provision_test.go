package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/gatedock/gatedock/internal/store"
)

func TestMapIdPGroups(t *testing.T) {
	mapping := map[string]string{
		"employee": "Employee",
		"staff":    "Staff",
		"skip-me":  "",
	}
	got := auth.MapIdPGroups([]string{"employee", "cn=Ops", "employee", " skip-me ", "staff"}, mapping)
	want := []string{"Employee", "cn=Ops", "Staff"}
	if len(got) != len(want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %#v want %#v", got, want)
		}
	}
}

func TestUpsertFromSSOProvisionsAndSyncsGroups(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	p := &auth.Provisioner{Store: st}
	ctx := context.Background()

	// Manual group that must not be removed by IdP sync.
	manual := &store.Group{ID: iam.NewID(), Name: "Helpdesk", IdPMapped: false}
	if err := st.CreateGroup(ctx, manual); err != nil {
		t.Fatal(err)
	}

	user, err := p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey:  "saml:alice@example.edu",
		Username:    "alice",
		Email:       "alice@example.edu",
		DisplayName: "Alice Example",
		Groups:      []string{"Employee", "IT-Admins"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.IsLocal || user.OIDCSubject != "saml:alice@example.edu" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if !strings.HasPrefix(user.ID, "usr_") {
		t.Fatalf("SSO user id %q missing usr_ prefix", user.ID)
	}
	if err := st.AddUserToGroup(ctx, user.ID, manual.ID); err != nil {
		t.Fatal(err)
	}

	groups, err := st.ListUserGroups(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := groupNames(groups)
	for _, need := range []string{"Employee", "IT-Admins", "Helpdesk"} {
		if !names[need] {
			t.Fatalf("missing group %q in %#v", need, names)
		}
	}
	for _, g := range groups {
		if g.Name == "Employee" || g.Name == "IT-Admins" {
			if !g.IdPMapped {
				t.Fatalf("%s should be IdP-mapped", g.Name)
			}
			if !strings.HasPrefix(g.ID, "grp_") {
				t.Fatalf("IdP group %s id %q missing grp_ prefix", g.Name, g.ID)
			}
		}
	}

	// Second login: drop IT-Admins, keep Employee; manual Helpdesk stays.
	user, err = p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey:  "saml:alice@example.edu",
		Username:    "alice",
		Email:       "alice2@example.edu",
		DisplayName: "Alice Updated",
		Groups:      []string{"Employee"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "alice2@example.edu" || user.DisplayName != "Alice Updated" {
		t.Fatalf("profile not updated: %+v", user)
	}
	groups, err = st.ListUserGroups(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	names = groupNames(groups)
	if !names["Employee"] || !names["Helpdesk"] || names["IT-Admins"] {
		t.Fatalf("unexpected groups after sync: %#v", names)
	}
}

func TestUpsertFromSSORefusesLocalUsernameTakeover(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	local := &store.User{ID: iam.NewID(), Username: "admin", IsLocal: true, Email: "a@b.c"}
	if err := st.CreateUser(ctx, local); err != nil {
		t.Fatal(err)
	}
	p := &auth.Provisioner{Store: st}
	_, err = p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey: "saml:admin@idp",
		Username:   "admin",
		Email:      "admin@idp",
	})
	if err == nil {
		t.Fatal("expected username conflict error")
	}
}

func TestUpsertFromSSORequiresSubjectAndUsername(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	p := &auth.Provisioner{Store: st}
	_, err = p.UpsertFromSSO(context.Background(), auth.SSOClaims{Username: "x"})
	if err == nil {
		t.Fatal("expected subject error")
	}
	_, err = p.UpsertFromSSO(context.Background(), auth.SSOClaims{SubjectKey: "saml:x"})
	if err == nil {
		t.Fatal("expected username error")
	}
}

func TestUpsertFromSSORejectsDisabledUser(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	p := &auth.Provisioner{Store: st}
	user, err := p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey: "saml:bob", Username: "bob", Email: "bob@example.edu",
	})
	if err != nil {
		t.Fatal(err)
	}
	user.Enabled = false
	if err := st.UpdateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	_, err = p.UpsertFromSSO(ctx, auth.SSOClaims{
		SubjectKey: "saml:bob", Username: "bob", Email: "bob@example.edu",
	})
	if err == nil {
		t.Fatal("expected disabled error")
	}
}

func groupNames(groups []store.Group) map[string]bool {
	out := map[string]bool{}
	for _, g := range groups {
		out[g.Name] = true
	}
	return out
}

func TestGetUserByOIDCSubject(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	u := &store.User{ID: iam.NewID(), Username: "sso", OIDCSubject: "saml:sub", IsLocal: false}
	if err := st.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetUserByOIDCSubject(ctx, "saml:sub")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != u.ID {
		t.Fatalf("id=%s", got.ID)
	}
	_, err = st.GetUserByOIDCSubject(ctx, "missing")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
}
