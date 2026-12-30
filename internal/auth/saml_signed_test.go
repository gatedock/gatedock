package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"encoding/xml"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
	"github.com/crewjam/saml/testsaml"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqlite"
)

func TestSAMLParseSignedAssertionAndProvision(t *testing.T) {
	idpKey, idpCert := mustTestKeyCert(t, "idp.example")
	spKey, spCert := mustTestKeyCert(t, "sp.example")

	acsURL := mustURL(t, "https://sp.example.com/auth/saml/acs")
	metaURL := mustURL(t, "https://sp.example.com/auth/saml/metadata")
	idpMetaURL := mustURL(t, "https://idp.example.com/metadata")
	idpSSOURL := mustURL(t, "https://idp.example.com/sso")

	idp := saml.IdentityProvider{
		Key:         idpKey,
		Certificate: idpCert,
		MetadataURL: *idpMetaURL,
		SSOURL:      *idpSSOURL,
	}
	idpMetadata := idp.Metadata()

	sp := saml.ServiceProvider{
		EntityID:          metaURL.String(),
		Key:               spKey,
		Certificate:       spCert,
		MetadataURL:       *metaURL,
		AcsURL:            *acsURL,
		IDPMetadata:       idpMetadata,
		AllowIDPInitiated: true,
	}
	idp.ServiceProviderProvider = &staticSPProvider{meta: sp.Metadata()}

	req, err := idp.NewIdpInitiatedRequest(
		httptest.NewRequest(http.MethodGet, "https://idp.example.com/idp-initiated", nil),
		metaURL.String(),
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	session := &saml.Session{
		ID:         "sess-1",
		NameID:     "alice@example.edu",
		UserName:   "alice@example.edu",
		Groups:     []string{"employee"},
		CreateTime: time.Now().UTC(),
	}
	if err := (saml.DefaultAssertionMaker{}).MakeAssertion(req, session); err != nil {
		t.Fatal(err)
	}
	// Attach attributes the way Shibboleth would.
	req.Assertion.AttributeStatements = []saml.AttributeStatement{{
		Attributes: []saml.Attribute{
			{FriendlyName: "eduPersonPrincipalName", Values: []saml.AttributeValue{{Value: "alice@example.edu"}}},
			{FriendlyName: "mail", Values: []saml.AttributeValue{{Value: "alice@example.edu"}}},
			{FriendlyName: "displayName", Values: []saml.AttributeValue{{Value: "Alice Example"}}},
			{FriendlyName: "eduPersonAffiliation", Values: []saml.AttributeValue{{Value: "employee"}}},
			{FriendlyName: "isMemberOf", Values: []saml.AttributeValue{{Value: "cn=IT-Admins,ou=groups,dc=example,dc=edu"}}},
		},
	}}
	if err := req.MakeResponse(); err != nil {
		t.Fatal(err)
	}
	doc := etree.NewDocument()
	doc.SetRoot(req.ResponseEl)
	raw, err := doc.WriteToBytes()
	if err != nil {
		t.Fatal(err)
	}

	assertion, err := sp.ParseXMLResponse(raw, []string{""}, *acsURL)
	if err != nil {
		t.Fatalf("ParseXMLResponse: %v", err)
	}

	claims, err := auth.ClaimsFromAssertion(assertion, config.SAMLAttributeMapping{}, map[string]string{
		"employee": "Employee",
		"cn=IT-Admins,ou=groups,dc=example,dc=edu": "IT-Admins",
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "alice@example.edu" {
		t.Fatalf("username=%q", claims.Username)
	}

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	p := &auth.Provisioner{Store: st}
	user, err := p.UpsertFromSSO(t.Context(), claims)
	if err != nil {
		t.Fatal(err)
	}
	if user.OIDCSubject != "saml:alice@example.edu" {
		t.Fatalf("subject=%q", user.OIDCSubject)
	}
	groups, err := st.ListUserGroups(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, g := range groups {
		names[g.Name] = true
	}
	if !names["Employee"] || !names["IT-Admins"] {
		t.Fatalf("groups=%#v", names)
	}
}

func TestSAMLProviderInitServesMetadata(t *testing.T) {
	dir := t.TempDir()
	idpKey, idpCert := mustTestKeyCert(t, "idp.example")
	spKey, spCert := mustTestKeyCert(t, "sp.example")
	writePEM(t, filepath.Join(dir, "idp.crt"), "CERTIFICATE", idpCert.Raw)
	writePEMKey(t, filepath.Join(dir, "idp.key"), idpKey)
	writePEM(t, filepath.Join(dir, "sp.crt"), "CERTIFICATE", spCert.Raw)
	writePEMKey(t, filepath.Join(dir, "sp.key"), spKey)

	idp := saml.IdentityProvider{
		Key:         idpKey,
		Certificate: idpCert,
		MetadataURL: *mustURL(t, "https://idp.example.com/metadata"),
		SSOURL:      *mustURL(t, "https://idp.example.com/sso"),
	}
	md, err := xml.MarshalIndent(idp.Metadata(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	idpMetaPath := filepath.Join(dir, "idp-metadata.xml")
	if err := os.WriteFile(idpMetaPath, md, 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sessions := &auth.SessionManager{
		Store: st, IAM: &iam.Service{Store: st},
		CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
	}
	provider := &auth.SAMLProvider{
		Cfg: config.SAMLConfig{
			Enabled:       true,
			MetadataFile:  idpMetaPath,
			EntityID:      "https://sp.example.com/auth/saml/metadata",
			ACSURL:        "https://sp.example.com/auth/saml/acs",
			SPMetadataURL: "https://sp.example.com/auth/saml/metadata",
			CertFile:      filepath.Join(dir, "sp.crt"),
			KeyFile:       filepath.Join(dir, "sp.key"),
			SignRequests:  true,
		},
		PublicURL:   "https://sp.example.com",
		Sessions:    sessions,
		Provisioner: &auth.Provisioner{Store: st},
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	provider.ServeMetadata(rr, httptest.NewRequest(http.MethodGet, "/auth/saml/metadata", nil))
	if rr.Code != 200 {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	ct := rr.Header().Get("Content-Type")
	if ct == "" {
		t.Fatal("missing content-type")
	}
	body := rr.Body.String()
	for _, need := range []string{"EntityDescriptor", "SPSSODescriptor", "AssertionConsumerService"} {
		if !strings.Contains(body, need) {
			t.Fatalf("metadata missing %q: %s", need, body[:min(200, len(body))])
		}
	}
}

func TestSAMLBeginLoginTracksConsoleReturnURI(t *testing.T) {
	dir := t.TempDir()
	idpKey, idpCert := mustTestKeyCert(t, "idp.example")
	spKey, spCert := mustTestKeyCert(t, "sp.example")
	writePEM(t, filepath.Join(dir, "idp.crt"), "CERTIFICATE", idpCert.Raw)
	writePEMKey(t, filepath.Join(dir, "idp.key"), idpKey)
	writePEM(t, filepath.Join(dir, "sp.crt"), "CERTIFICATE", spCert.Raw)
	writePEMKey(t, filepath.Join(dir, "sp.key"), spKey)

	idp := saml.IdentityProvider{
		Key:         idpKey,
		Certificate: idpCert,
		MetadataURL: *mustURL(t, "https://idp.example.com/metadata"),
		SSOURL:      *mustURL(t, "https://idp.example.com/sso"),
	}
	md, err := xml.MarshalIndent(idp.Metadata(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	idpMetaPath := filepath.Join(dir, "idp-metadata.xml")
	if err := os.WriteFile(idpMetaPath, md, 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sessions := &auth.SessionManager{
		Store: st, IAM: &iam.Service{Store: st},
		CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
	}
	provider := &auth.SAMLProvider{
		Cfg: config.SAMLConfig{
			Enabled:       true,
			MetadataFile:  idpMetaPath,
			EntityID:      "https://sp.example.com/auth/saml/metadata",
			ACSURL:        "https://sp.example.com/auth/saml/acs",
			SPMetadataURL: "https://sp.example.com/auth/saml/metadata",
			CertFile:      filepath.Join(dir, "sp.crt"),
			KeyFile:       filepath.Join(dir, "sp.key"),
			SignRequests:  true,
		},
		PublicURL:   "https://sp.example.com",
		Sessions:    sessions,
		Provisioner: &auth.Provisioner{Store: st},
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "https://sp.example.com/auth/saml/login", nil)
	if err := provider.BeginLogin(rr, req); err != nil {
		t.Fatal(err)
	}
	if rr.Code != http.StatusFound && rr.Code != http.StatusOK {
		t.Fatalf("BeginLogin status=%d body=%s", rr.Code, rr.Body.String())
	}

	states, err := st.ListLoginStates(t.Context(), "saml")
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 {
		t.Fatalf("login states=%d", len(states))
	}
	var tracked samlsp.TrackedRequest
	if err := json.Unmarshal([]byte(states[0].Payload), &tracked); err != nil {
		t.Fatal(err)
	}
	if tracked.URI != "/" {
		t.Fatalf("tracked URI=%q, want / so ACS does not bounce back to /auth/saml/login", tracked.URI)
	}
}

func TestSAMLRoundTripReturnsToOriginalPath(t *testing.T) {
	provider, idp := startSAMLTestProvider(t)
	loc := beginSAMLLogin(t, provider, "/apps/audit/?tab=recent")
	relay, samlResponse := issueSAMLResponse(t, idp, loc)
	form := url.Values{"SAMLResponse": {samlResponse}, "RelayState": {relay}}
	req := httptest.NewRequest(http.MethodPost, "https://sp.example.com/auth/saml/acs", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	provider.ServeACS(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("ACS status=%d body=%s", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Location"); got != "/apps/audit/?tab=recent" {
		t.Fatalf("ACS redirect=%q", got)
	}
}

func TestSAMLTamperedRelayStateRejected(t *testing.T) {
	provider, idp := startSAMLTestProvider(t)
	loc := beginSAMLLogin(t, provider, "/apps/audit/")
	relay, samlResponse := issueSAMLResponse(t, idp, loc)
	tampered := relay[:len(relay)-2] + "zz"
	form := url.Values{"SAMLResponse": {samlResponse}, "RelayState": {tampered}}
	req := httptest.NewRequest(http.MethodPost, "https://sp.example.com/auth/saml/acs", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	provider.ServeACS(rr, req)
	if loc := rr.Header().Get("Location"); loc == "/apps/audit/" || strings.Contains(loc, "evil") {
		t.Fatalf("tampered RelayState redirected to %q", loc)
	}
	if rr.Code == http.StatusFound && rr.Header().Get("Location") != "/" {
		t.Fatalf("tampered RelayState status=%d loc=%q", rr.Code, rr.Header().Get("Location"))
	}
}

func startSAMLTestProvider(t *testing.T) (*auth.SAMLProvider, saml.IdentityProvider) {
	t.Helper()
	dir := t.TempDir()
	idpKey, idpCert := mustTestKeyCert(t, "idp.example")
	spKey, spCert := mustTestKeyCert(t, "sp.example")
	writePEM(t, filepath.Join(dir, "idp.crt"), "CERTIFICATE", idpCert.Raw)
	writePEMKey(t, filepath.Join(dir, "idp.key"), idpKey)
	writePEM(t, filepath.Join(dir, "sp.crt"), "CERTIFICATE", spCert.Raw)
	writePEMKey(t, filepath.Join(dir, "sp.key"), spKey)

	idp := saml.IdentityProvider{
		Key:         idpKey,
		Certificate: idpCert,
		MetadataURL: *mustURL(t, "https://idp.example.com/metadata"),
		SSOURL:      *mustURL(t, "https://idp.example.com/sso"),
	}
	md, err := xml.MarshalIndent(idp.Metadata(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	idpMetaPath := filepath.Join(dir, "idp-metadata.xml")
	if err := os.WriteFile(idpMetaPath, md, 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	provider := &auth.SAMLProvider{
		Cfg: config.SAMLConfig{
			Enabled:       true,
			MetadataFile:  idpMetaPath,
			EntityID:      "https://sp.example.com/auth/saml/metadata",
			ACSURL:        "https://sp.example.com/auth/saml/acs",
			SPMetadataURL: "https://sp.example.com/auth/saml/metadata",
			CertFile:      filepath.Join(dir, "sp.crt"),
			KeyFile:       filepath.Join(dir, "sp.key"),
			SignRequests:  true,
		},
		PublicURL: "https://sp.example.com",
		Sessions: &auth.SessionManager{
			Store: st, IAM: &iam.Service{Store: st},
			CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
		},
		Provisioner: &auth.Provisioner{Store: st},
		StateKey:    []byte("0123456789abcdef0123456789abcdef"),
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}
	spMeta := provider.Middleware().ServiceProvider.Metadata()
	idp.ServiceProviderProvider = &staticSPProvider{meta: spMeta}
	return provider, idp
}

func beginSAMLLogin(t *testing.T, provider *auth.SAMLProvider, ret string) *url.URL {
	t.Helper()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "https://sp.example.com/auth/saml/login?return="+url.QueryEscape(ret), nil)
	if err := provider.BeginLogin(rr, req); err != nil {
		t.Fatal(err)
	}
	if rr.Code != http.StatusFound {
		t.Fatalf("BeginLogin status=%d body=%s", rr.Code, rr.Body.String())
	}
	loc, err := url.Parse(rr.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func issueSAMLResponse(t *testing.T, idp saml.IdentityProvider, loginLoc *url.URL) (relay, samlResponse string) {
	t.Helper()
	idpReq, err := saml.NewIdpAuthnRequest(&idp, httptest.NewRequest(http.MethodGet, loginLoc.String(), nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := idpReq.Validate(); err != nil {
		t.Fatal(err)
	}
	session := &saml.Session{
		ID:         "sess-1",
		NameID:     "alice@example.edu",
		UserName:   "alice@example.edu",
		CreateTime: time.Now().UTC(),
	}
	if err := (saml.DefaultAssertionMaker{}).MakeAssertion(idpReq, session); err != nil {
		t.Fatal(err)
	}
	idpReq.Assertion.AttributeStatements = []saml.AttributeStatement{{
		Attributes: []saml.Attribute{
			{FriendlyName: "eduPersonPrincipalName", Values: []saml.AttributeValue{{Value: "alice@example.edu"}}},
			{FriendlyName: "mail", Values: []saml.AttributeValue{{Value: "alice@example.edu"}}},
			{FriendlyName: "displayName", Values: []saml.AttributeValue{{Value: "Alice Example"}}},
		},
	}}
	if err := idpReq.MakeAssertionEl(); err != nil {
		t.Fatal(err)
	}
	if err := idpReq.MakeResponse(); err != nil {
		t.Fatal(err)
	}
	doc := etree.NewDocument()
	doc.SetRoot(idpReq.ResponseEl)
	raw, err := doc.WriteToBytes()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testsaml.ParseRedirectRequest(loginLoc); err != nil {
		t.Fatal(err)
	}
	return idpReq.RelayState, base64.StdEncoding.EncodeToString(raw)
}

type staticSPProvider struct {
	meta *saml.EntityDescriptor
}

func (s *staticSPProvider) GetServiceProvider(r *http.Request, serviceProviderID string) (*saml.EntityDescriptor, error) {
	return s.meta, nil
}

func mustTestKeyCert(t *testing.T, cn string) (*rsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return key, cert
}

func writePEM(t *testing.T, path, typ string, der []byte) {
	t.Helper()
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writePEMKey(t *testing.T, path string, key *rsa.PrivateKey) {
	t.Helper()
	writePEM(t, path, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key))
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
