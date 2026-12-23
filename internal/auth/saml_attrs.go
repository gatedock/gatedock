package auth

import (
	"errors"
	"strings"

	"github.com/crewjam/saml"
	"github.com/gatedock/gatedock/internal/config"
)

const (
	// EPPNOID is the eduPersonPrincipalName SAML attribute OID.
	EPPNOID = "urn:oid:1.3.6.1.4.1.5923.1.1.1.6"

	samlNameIDTransient   = "urn:oasis:names:tc:SAML:2.0:nameid-format:transient"
	samlNameIDPersistent  = "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
	samlNameIDUnspecified = "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"
)

// DenyReasonMissingUserID is recorded on auth.login.failed when an SSO login
// cannot be linked to a stable user identifier.
const DenyReasonMissingUserID = "missing_user_id"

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

// LookupUserID returns the stable user_id attribute value, matching FriendlyName,
// configured Name, or (when user_id is ePPN) the eduPersonPrincipalName OID.
func (a AssertionAttributes) LookupUserID(userIDAttr string) string {
	userIDAttr = strings.TrimSpace(userIDAttr)
	if userIDAttr == "" {
		userIDAttr = "eduPersonPrincipalName"
	}
	if v := a.Get(userIDAttr); v != "" {
		return v
	}
	if userIDAttr == "eduPersonPrincipalName" || userIDAttr == EPPNOID {
		if v := a.Get(EPPNOID); v != "" {
			return v
		}
		if v := a.Get("eduPersonPrincipalName"); v != "" {
			return v
		}
	}
	return ""
}

// LoginError is an SSO login failure that should be audited with a deny reason.
type LoginError struct {
	Message    string
	DenyReason string
}

func (e *LoginError) Error() string { return e.Message }

// SAMLLoginError is an alias retained for SAML call sites.
type SAMLLoginError = LoginError

// DenyReasonOf returns an SSO deny reason when err carries one.
func DenyReasonOf(err error) string {
	var e *LoginError
	if errors.As(err, &e) {
		return e.DenyReason
	}
	return ""
}

func nameIDUsableForLinking(format, value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	f := strings.TrimSpace(format)
	if f == "" || f == samlNameIDUnspecified || f == samlNameIDPersistent {
		return true
	}
	// Other non-transient formats (email, X.509, ...) are treated as stable identifiers.
	return f != samlNameIDTransient
}

// ClaimsFromAssertion maps a verified SAML assertion into SSOClaims using attr mapping and group mapping.
func ClaimsFromAssertion(assertion *saml.Assertion, attrs config.SAMLAttributeMapping, groupMapping map[string]string) (SSOClaims, error) {
	attrs = attrs.Effective()
	a := AttributesFromAssertion(assertion)

	var nameID, nameIDFormat string
	if assertion != nil && assertion.Subject != nil && assertion.Subject.NameID != nil {
		nameID = strings.TrimSpace(assertion.Subject.NameID.Value)
		nameIDFormat = strings.TrimSpace(assertion.Subject.NameID.Format)
	}

	userID := a.LookupUserID(attrs.UserID)
	subjectID := userID
	if subjectID == "" {
		if nameIDUsableForLinking(nameIDFormat, nameID) {
			subjectID = nameID
		} else {
			return SSOClaims{}, &LoginError{
				Message:    "SAML login failed: missing stable user_id attribute " + attrs.UserID + " and NameID is transient or empty; configure the IdP to release " + attrs.UserID + " (or a persistent NameID)",
				DenyReason: DenyReasonMissingUserID,
			}
		}
	}

	username := a.Get(attrs.Username)
	if username == "" {
		username = userID
	}
	if username == "" {
		username = nameID
	}
	email := a.Get(attrs.Email)
	displayName := a.Get(attrs.DisplayName)

	rawGroups := append([]string{}, a.GetAll(attrs.Groups)...)
	rawGroups = append(rawGroups, a.GetAll(attrs.Affiliation)...)

	claims := SSOClaims{
		SubjectKey:  "saml:" + subjectID,
		Username:    username,
		Email:       email,
		DisplayName: displayName,
		Groups:      MapIdPGroups(rawGroups, groupMapping),
	}
	if claims.Username == "" {
		return claims, errMissingUsername
	}
	return claims, nil
}

var errMissingUsername = errSSO("SAML assertion missing username attribute, user_id, and NameID")

type ssoError string

func (e ssoError) Error() string { return string(e) }
func errSSO(msg string) error    { return ssoError(msg) }
