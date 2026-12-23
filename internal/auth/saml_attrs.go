package auth

import (
	"strings"

	"github.com/crewjam/saml"
	"github.com/gatedock/gatedock/internal/config"
)

// AssertionAttributes indexes SAML assertion attributes by Name and FriendlyName.
type AssertionAttributes map[string][]string

// AttributesFromAssertion collects attribute values keyed by Name and FriendlyName.
func AttributesFromAssertion(assertion *saml.Assertion) AssertionAttributes {
	out := AssertionAttributes{}
	if assertion == nil {
		return out
	}
	for _, stmt := range assertion.AttributeStatements {
		for _, attr := range stmt.Attributes {
			vals := make([]string, 0, len(attr.Values))
			for _, v := range attr.Values {
				if s := strings.TrimSpace(v.Value); s != "" {
					vals = append(vals, s)
				}
			}
			if len(vals) == 0 {
				continue
			}
			if attr.Name != "" {
				out[attr.Name] = append(out[attr.Name], vals...)
			}
			if attr.FriendlyName != "" {
				out[attr.FriendlyName] = append(out[attr.FriendlyName], vals...)
			}
		}
	}
	return out
}

// Get returns the first value for key, or "".
func (a AssertionAttributes) Get(key string) string {
	vals := a[key]
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

// GetAll returns all values for key.
func (a AssertionAttributes) GetAll(key string) []string {
	if len(a[key]) == 0 {
		return nil
	}
	out := make([]string, len(a[key]))
	copy(out, a[key])
	return out
}

// ClaimsFromAssertion maps a verified SAML assertion into SSOClaims using attr mapping and group mapping.
func ClaimsFromAssertion(assertion *saml.Assertion, attrs config.SAMLAttributeMapping, groupMapping map[string]string) (SSOClaims, error) {
	attrs = attrs.Effective()
	a := AttributesFromAssertion(assertion)

	var nameID string
	if assertion != nil && assertion.Subject != nil && assertion.Subject.NameID != nil {
		nameID = strings.TrimSpace(assertion.Subject.NameID.Value)
	}

	username := a.Get(attrs.Username)
	if username == "" {
		username = nameID
	}
	email := a.Get(attrs.Email)
	displayName := a.Get(attrs.DisplayName)

	rawGroups := append([]string{}, a.GetAll(attrs.Groups)...)
	rawGroups = append(rawGroups, a.GetAll(attrs.Affiliation)...)

	claims := SSOClaims{
		SubjectKey:  "saml:" + nameID,
		Username:    username,
		Email:       email,
		DisplayName: displayName,
		Groups:      MapIdPGroups(rawGroups, groupMapping),
	}
	if nameID == "" {
		return claims, errMissingNameID
	}
	if claims.Username == "" {
		return claims, errMissingUsername
	}
	return claims, nil
}

var (
	errMissingNameID   = errSSO("SAML assertion missing NameID")
	errMissingUsername = errSSO("SAML assertion missing username attribute and NameID")
)

type ssoError string

func (e ssoError) Error() string { return string(e) }
func errSSO(msg string) error    { return ssoError(msg) }
