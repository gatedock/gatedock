package auth_test

import (
	"testing"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
)

func TestClaimsFromOIDCMapping(t *testing.T) {
	raw := map[string]any{
		"sub":         "abc-123",
		"email":       "alice@example.edu",
		"name":        "Alice Example",
		"groups":      []any{"employee", "cn=IT-Admins,ou=groups,dc=example,dc=edu"},
		"affiliation": "staff",
	}
	claims, err := auth.ClaimsFromOIDC(raw, "https://login.example.edu/realms/campus", config.OIDCClaimMapping{}, map[string]string{
		"employee": "Employee",
		"staff":    "Staff",
		"cn=IT-Admins,ou=groups,dc=example,dc=edu": "IT-Admins",
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectKey != "oidc:login.example.edu:abc-123" {
		t.Fatalf("subject=%q", claims.SubjectKey)
	}
	if claims.Username != "alice@example.edu" || claims.Email != "alice@example.edu" || claims.DisplayName != "Alice Example" {
		t.Fatalf("%+v", claims)
	}
	want := map[string]bool{"Employee": true, "IT-Admins": true, "Staff": true}
	for _, g := range claims.Groups {
		if !want[g] {
			t.Fatalf("unexpected group %q in %#v", g, claims.Groups)
		}
		delete(want, g)
	}
	if len(want) != 0 {
		t.Fatalf("missing groups %#v", want)
	}
}

func TestClaimsFromOIDCCustomUserID(t *testing.T) {
	raw := map[string]any{
		"sub":                    "transient-ish",
		"eduPersonPrincipalName": "user12345@example.edu",
		"email":                  "user12345@example.edu",
	}
	claims, err := auth.ClaimsFromOIDC(raw, "https://oidc.example.edu", config.OIDCClaimMapping{
		UserID: "eduPersonPrincipalName",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectKey != "oidc:oidc.example.edu:user12345@example.edu" {
		t.Fatalf("subject=%q", claims.SubjectKey)
	}
	if claims.Username != "user12345@example.edu" {
		t.Fatalf("username=%q", claims.Username)
	}
}

func TestClaimsFromOIDCMissingUserID(t *testing.T) {
	_, err := auth.ClaimsFromOIDC(map[string]any{
		"email": "nobody@example.com",
	}, "https://login.example", config.OIDCClaimMapping{}, nil)
	if err == nil {
		t.Fatal("expected missing user_id error")
	}
	if auth.DenyReasonOf(err) != auth.DenyReasonMissingUserID {
		t.Fatalf("deny_reason=%q err=%v", auth.DenyReasonOf(err), err)
	}
}

func TestClaimsFromOIDCGroupsAsString(t *testing.T) {
	claims, err := auth.ClaimsFromOIDC(map[string]any{
		"sub":    "u1",
		"groups": "Employee",
	}, "https://idp.example", config.OIDCClaimMapping{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims.Groups) != 1 || claims.Groups[0] != "Employee" {
		t.Fatalf("%#v", claims.Groups)
	}
}

func TestClaimsFromOIDCPreferredUsernameFallback(t *testing.T) {
	claims, err := auth.ClaimsFromOIDC(map[string]any{
		"sub":                "u1",
		"preferred_username": "alice",
		"name":               "Alice",
	}, "https://idp.example", config.OIDCClaimMapping{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "alice" || claims.DisplayName != "Alice" {
		t.Fatalf("%+v", claims)
	}
}
