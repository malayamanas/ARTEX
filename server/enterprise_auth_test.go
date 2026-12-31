package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/crewjam/saml"
	"github.com/go-ldap/ldap/v3"
)

func enterpriseFixture(t *testing.T) *enterpriseAuth {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"enterprise-auth.json": `{"Origin":"https://console.example","SAML":true,"LDAP":{"URL":"ldaps://directory.example","BaseDN":"dc=example","ProviderID":"staff","LoginAttribute":"uid"}}`,
		"saml-idp.xml":         `<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="test-idp"><IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol"><SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://idp.example/login"/></IDPSSODescriptor></EntityDescriptor>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	e := loadEnterprise(dir)
	if e.directory == nil || e.sp == nil {
		t.Fatal("providers not loaded")
	}
	return e
}

func TestEnterpriseConfig(t *testing.T) {
	dir := t.TempDir()
	for _, cfg := range []string{"", `{"Origin":"https://console.example","LDAP":{"URL":"ldap://directory.example","BaseDN":"dc=example","ProviderID":"staff","LoginAttribute":"uid"}}`, `{"Origin":"http://console.example","SAML":true}`} {
		if cfg != "" {
			if err := os.WriteFile(filepath.Join(dir, "enterprise-auth.json"), []byte(cfg), 0600); err != nil {
				t.Fatal(err)
			}
		}
		e := loadEnterprise(dir)
		if e.directory != nil || e.sp != nil {
			t.Fatal("unexpected external provider")
		}
	}
	e := enterpriseFixture(t)
	if e.directory.authenticate("alice", "") != "" {
		t.Fatal("blank password accepted")
	}
}

func TestEnterpriseSAMLStart(t *testing.T) {
	e := enterpriseFixture(t)
	s := &Server{enterprise: e, loginLimit: newLoginLimiter(time.Now)}
	w := httptest.NewRecorder()
	s.samlMetadata(w, httptest.NewRequest("GET", "/api/auth/saml/metadata", nil))
	if !strings.Contains(w.Body.String(), "https://console.example/api/auth/saml/acs") {
		t.Fatal(w.Body.String())
	}
	r := httptest.NewRequest("POST", "/api/auth/saml/start", nil)
	w = httptest.NewRecorder()
	s.samlStart(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r.Header.Set("Origin", e.origin)
	w = httptest.NewRecorder()
	s.samlStart(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "https://idp.example/login") {
		t.Fatal(w.Body.String())
	}
	cookie := w.Result().Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly {
		t.Fatal("insecure flow cookie")
	}
	f := e.flows[cookie.Value]
	form := url.Values{"RelayState": {f.relay}, "SAMLResponse": {"invalid"}}
	r = httptest.NewRequest("POST", "/api/auth/saml/acs", strings.NewReader(form.Encode()))
	r.AddCookie(cookie)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	s.samlACS(w, r)
	if w.Header().Get("Location") != "/login?sso=failed" || len(e.flows) != 0 {
		t.Fatal("bad response was not rejected and consumed")
	}
}

type enterpriseSessions struct{ *memSessions }

func (m enterpriseSessions) GetUserByIdentity(provider, subject string) (*db.User, error) {
	if provider != "saml:test-idp" || subject != "stable-id" {
		return nil, nil
	}
	return m.GetUserByUsername("alice")
}

func TestEnterpriseLogin(t *testing.T) {
	e := enterpriseFixture(t)
	store := enterpriseSessions{newMemSessions()}
	u := store.addUser(t, "alice", "")
	s := &Server{enterprise: e, jwtKey: []byte("0123456789abcdef0123456789abcdef"), sessions: store, loginLimit: newLoginLimiter(time.Now)}
	for _, tc := range []struct {
		subject, source string
		disabled        bool
		want            int
	}{
		{"alice", "saml", false, 401}, {"stable-id", "local", false, 401}, {"stable-id", "saml", true, 403}, {"stable-id", "saml", false, 200},
	} {
		u.Source = tc.source
		store.setDisabled("alice", tc.disabled)
		w := httptest.NewRecorder()
		e.put(w, samlFlow{subject: tc.subject})
		cookie := w.Result().Cookies()[0]
		for _, want := range []int{tc.want, 401} {
			r := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"method":"saml"}`))
			r.Header.Set("Origin", e.origin)
			r.AddCookie(cookie)
			w = httptest.NewRecorder()
			s.login(w, r)
			if w.Code != want {
				t.Fatalf("%+v: got %d want %d", tc, w.Code, want)
			}
			if want == 200 {
				tokenOf(t, w)
			}
		}
	}
}

type fixtureDirectory struct {
	entries []*ldap.Entry
	filter  string
}

func (c *fixtureDirectory) Bind(dn, password string) error {
	if dn == "uid=test,dc=example" && password == "fixture" {
		return nil
	}
	return errors.New("rejected")
}

func (c *fixtureDirectory) Search(query *ldap.SearchRequest) (*ldap.SearchResult, error) {
	c.filter = query.Filter
	return &ldap.SearchResult{Entries: c.entries}, nil
}

func TestEnterpriseDirectory(t *testing.T) {
	d := enterpriseFixture(t).directory
	entry := ldap.NewEntry("uid=test,dc=example", map[string][]string{"entryUUID": {"uuid-1"}, "objectGUID": {"0123456789abcdef"}})
	c := &fixtureDirectory{entries: []*ldap.Entry{entry}}
	if d.verify(c, "test", "fixture") != "uuid-1" || c.filter != "(uid=test)" {
		t.Fatal("directory lookup failed")
	}
	if d.verify(c, "test", "wrong") != "" {
		t.Fatal("invalid bind accepted")
	}
	d.LoginAttribute = "sAMAccountName"
	if d.verify(c, "test", "fixture") != "30313233343536373839616263646566" || c.filter != "(sAMAccountName=test)" {
		t.Fatal("AD lookup failed")
	}
	c.entries = append(c.entries, entry)
	if d.verify(c, "test", "fixture") != "" {
		t.Fatal("ambiguous result accepted")
	}
}

func TestEnterpriseSignedAssertion(t *testing.T) {
	e := enterpriseFixture(t)
	s := &Server{enterprise: e}
	// Use the standard library's ephemeral TLS test credentials as an IdP fixture.
	ts := httptest.NewTLSServer(http.NotFoundHandler())
	defer ts.Close()
	issuer, _ := url.Parse("https://idp.example/metadata")
	endpoint, _ := url.Parse("https://idp.example/login")
	idp := &saml.IdentityProvider{Key: ts.TLS.Certificates[0].PrivateKey, Certificate: ts.Certificate(), MetadataURL: *issuer, SSOURL: *endpoint}
	e.sp.IDPMetadata = idp.Metadata()
	auth, err := e.sp.MakeAuthenticationRequest(endpoint.String(), saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		t.Fatal(err)
	}
	meta := e.sp.Metadata()
	descriptor := &meta.SPSSODescriptors[0]
	now := time.Now()
	req := &saml.IdpAuthnRequest{IDP: idp, HTTPRequest: httptest.NewRequest("GET", endpoint.String(), nil), Request: *auth, ServiceProviderMetadata: meta, SPSSODescriptor: descriptor, ACSEndpoint: &descriptor.AssertionConsumerServices[0], Now: now}
	session := &saml.Session{NameID: "stable-id", NameIDFormat: string(saml.PersistentNameIDFormat), CreateTime: now, ExpireTime: now.Add(time.Hour), Index: "id"}
	if err := (saml.DefaultAssertionMaker{}).MakeAssertion(req, session); err != nil {
		t.Fatal(err)
	}
	post, err := req.PostBinding()
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	e.put(w, samlFlow{request: auth.ID, relay: "relay"})
	form := url.Values{"RelayState": {"relay"}, "SAMLResponse": {post.SAMLResponse}}
	r := httptest.NewRequest("POST", "/api/auth/saml/acs", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(w.Result().Cookies()[0])
	w = httptest.NewRecorder()
	s.samlACS(w, r)
	if w.Header().Get("Location") != "/login?sso=finish" {
		t.Fatal("signed response rejected")
	}
	if e.flows[w.Result().Cookies()[0].Value].subject != "stable-id" {
		t.Fatal("wrong subject")
	}
}
