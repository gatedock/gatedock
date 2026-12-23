package auth_test

import (
	"testing"

	"github.com/crewjam/saml"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
)

func TestClaimsFromAssertionMapping(t *testing.T) {
	assertion := &saml.Assertion{
		Subject: &saml.Subject{
			NameID: &saml.NameID{Value: "alice@temple.edu"},
		},
		AttributeStatements: []saml.AttributeStatement{{
			Attributes: []saml.Attribute{
				{
					FriendlyName: "eduPersonPrincipalName",
					Name:         "urn:oid:1.3.6.1.4.1.5923.1.1.1.6",
					Values:       []saml.AttributeValue{{Value: "alice@temple.edu"}},
				},
				{
					FriendlyName: "mail",
					Name:         "urn:oid:0.9.2342.19200300.100.1.3",
					Values:       []saml.AttributeValue{{Value: "alice@temple.edu"}},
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
						{Value: "cn=ITS-Telecom,ou=groups,dc=temple,dc=edu"},
					},
				},
			},
		}},
	}

	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, map[string]string{
		"employee": "Employee",
		"cn=ITS-Telecom,ou=groups,dc=temple,dc=edu": "ITS-Telecom",
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectKey != "saml:alice@temple.edu" {
		t.Fatalf("subject=%q", claims.SubjectKey)
	}
	if claims.Username != "alice@temple.edu" || claims.Email != "alice@temple.edu" || claims.DisplayName != "Alice Example" {
		t.Fatalf("claims=%+v", claims)
	}
	got := map[string]bool{}
	for _, g := range claims.Groups {
		got[g] = true
	}
	for _, need := range []string{"Employee", "member", "ITS-Telecom"} {
		if !got[need] {
			t.Fatalf("missing mapped group %q in %#v", need, claims.Groups)
		}
	}
}

func TestClaimsFromAssertionFallsBackToNameID(t *testing.T) {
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

func TestClaimsFromAssertionRequiresNameID(t *testing.T) {
	_, err := auth.ClaimsFromAssertion(&saml.Assertion{}, config.SAMLAttributeMapping{}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
