package auth_test

import (
	"strings"
	"testing"

	"github.com/crewjam/saml"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
)

func TestClaimsFromAssertionMapping(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{
			NameID: &saml.NameID{Value: "alice@example.edu"},
		},
		AttributeStatements: []saml.AttributeStatement{{
			Attributes: []saml.Attribute{
				{
					FriendlyName: "eduPersonPrincipalName",
					Name:         "urn:oid:1.3.6.1.4.1.5923.1.1.1.6",
					Values:       []saml.AttributeValue{{Value: "alice@example.edu"}},
				},
				{
					FriendlyName: "mail",
					Name:         "urn:oid:0.9.2342.19200300.100.1.3",
					Values:       []saml.AttributeValue{{Value: "alice@example.edu"}},
				},
				{
					FriendlyName: "displayName",
					Values:       []saml.AttributeValue{{Value: "Alice Example"}},
				},
				{
					FriendlyName: "eduPersonAffiliation",
					Values: []saml.AttributeValue{
						{Value: "employee"},
						{Value: "member"},
					},
				},
				{
					FriendlyName: "isMemberOf",
					Values: []saml.AttributeValue{
						{Value: "cn=IT-Admins,ou=groups,dc=example,dc=edu"},
					},
				},
			},
		}},
	}

	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, map[string]string{
		"employee": "Employee",
		"cn=IT-Admins,ou=groups,dc=example,dc=edu": "IT-Admins",
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectKey != "saml:alice@example.edu" {
		t.Fatalf("subject=%q", claims.SubjectKey)
	}
	if claims.Username != "alice@example.edu" || claims.Email != "alice@example.edu" || claims.DisplayName != "Alice Example" {
		t.Fatalf("claims=%+v", claims)
	}
	got := map[string]bool{}
	for _, g := range claims.Groups {
		got[g] = true
	}
	for _, need := range []string{"Employee", "member", "IT-Admins"} {
		if !got[need] {
			t.Fatalf("missing mapped group %q in %#v", need, claims.Groups)
		}
	}
}

func TestClaimsFromAssertionLinksOnUserIDDespiteTransientNameID(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{
			NameID: &saml.NameID{
				Format: "urn:oasis:names:tc:SAML:2.0:nameid-format:transient",
				Value:  "_transient-session-abc",
			},
		},
		AttributeStatements: []saml.AttributeStatement{{
			Attributes: []saml.Attribute{{
				Name:   auth.EPPNOID,
				Values: []saml.AttributeValue{{Value: "user12345@example.edu"}},
			}},
		}},
	}
	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectKey != "saml:user12345@example.edu" {
		t.Fatalf("subject=%q", claims.SubjectKey)
	}
	if claims.Username != "user12345@example.edu" {
		t.Fatalf("username=%q", claims.Username)
	}
}

func TestClaimsFromAssertionFallsBackToPersistentNameID(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{NameID: &saml.NameID{
			Format: "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent",
			Value:  "uid=bob",
		}},
	}
	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "uid=bob" || claims.SubjectKey != "saml:uid=bob" {
		t.Fatalf("%+v", claims)
	}
}

func TestClaimsFromAssertionFallsBackToUnspecifiedNameID(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{NameID: &saml.NameID{Value: "uid=bob"}},
	}
	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "uid=bob" || claims.SubjectKey != "saml:uid=bob" {
		t.Fatalf("%+v", claims)
	}
}

func TestClaimsFromAssertionRejectsTransientNameIDWithoutUserID(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{NameID: &saml.NameID{
			Format: "urn:oasis:names:tc:SAML:2.0:nameid-format:transient",
			Value:  "_transient-session-xyz",
		}},
	}
	_, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, nil)
	if err == nil {
		t.Fatal("expected missing user_id error")
	}
	if auth.DenyReasonOf(err) != auth.DenyReasonMissingUserID {
		t.Fatalf("deny_reason=%q err=%v", auth.DenyReasonOf(err), err)
	}
	if !strings.Contains(err.Error(), "transient") || !strings.Contains(err.Error(), "eduPersonPrincipalName") {
		t.Fatalf("unclear error: %v", err)
	}
}

func TestClaimsFromAssertionRequiresNameID(t *testing.T) {
	_, err := auth.ClaimsFromAssertion(&saml.Assertion{}, config.SAMLAttributeMapping{}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if auth.DenyReasonOf(err) != auth.DenyReasonMissingUserID {
		t.Fatalf("deny_reason=%q err=%v", auth.DenyReasonOf(err), err)
	}
}
