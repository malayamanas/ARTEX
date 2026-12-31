package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestManagedEnterpriseSettings(t *testing.T) {
	s := &Server{enterpriseKeyDir: t.TempDir()}
	call := func(body string, want int) string {
		t.Helper()
		rec := httptest.NewRecorder()
		s.putEnterpriseSettings(rec, httptest.NewRequest("PUT", "/", strings.NewReader(body)))
		if rec.Code != want {
			t.Fatalf("settings status=%d, want %d: %s", rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}
	const secret = "test-bind-secret"
	const ldap = `"LDAP":{"URL":"ldaps://directory.example","ProviderID":"staff","BaseDN":"dc=example","LoginAttribute":"uid","BindDN":"cn=reader,dc=example","BindPassword":"%s"}`
	const origin = `"Origin":"https://console.example"`
	// Use a certificate issued by the httptest HTTPS fixture to build IdP metadata.
	idp := httptest.NewTLSServer(http.NotFoundHandler())
	defer idp.Close()
	metadata := fmt.Sprintf(`<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="test-idp">
<IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
<KeyDescriptor use="signing"><KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#"><X509Data><X509Certificate>%s</X509Certificate></X509Data></KeyInfo></KeyDescriptor>
<SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://idp.example/login"/>
</IDPSSODescriptor></EntityDescriptor>`, base64.StdEncoding.EncodeToString(idp.Certificate().Raw))
	body := fmt.Sprintf(`{%s,"SAML":true,"Metadata":%q,%s}`, origin, metadata, fmt.Sprintf(ldap, secret))
	out := call(body, 200)
	if strings.Contains(out, secret) || !strings.Contains(out, `"BindPasswordSet":true`) ||
		!strings.Contains(out, `"SAMLProviderID":"saml:test-idp"`) {
		t.Fatal("provider response exposed a secret or omitted provider status")
	}
	if e := loadEnterprise(s.enterpriseKeyDir); e.sp == nil || e.directory == nil || e.directory.BindPassword != secret {
		t.Fatal("provider configuration did not survive restart")
	}
	st, err := os.Stat(filepath.Join(s.enterpriseKeyDir, managedEnterpriseFile))
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("private provider file: %v (%v)", st, err)
	}
	call(strings.ReplaceAll(body, secret, ""), 200)
	call(strings.ReplaceAll(body, "ldaps:", "ldap:"), 400)
	call(body+`{}`, 400)
	if cfg := s.activeEnterprise(); cfg.sp == nil || cfg.directory.BindPassword != secret {
		t.Fatal("invalid write or blank password discarded a running provider")
	}
	call(`{"Origin":"","SAML":false,"LDAP":null}`, 200)
	if e := loadEnterprise(s.enterpriseKeyDir); e.sp != nil || e.directory != nil {
		t.Fatal("disabled providers were restored after restart")
	}
}

func TestAccessSettingsRBAC(t *testing.T) {
	s, adminLogin := sessionTestServer(t)
	s.enterpriseKeyDir = t.TempDir()
	handler := s.Handler()
	admin := adminLogin()
	call := func(method, path, token, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "https://console.example"+path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if method != "GET" {
			r.Header.Set("Origin", "https://console.example")
			r.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s %s status=%d, want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}

	const usersPath = "/api/settings/access/users"
	const providersPath = "/api/settings/access/providers"
	const password = "example-original-1"
	const newPassword = "example-rotated-2"

	create := func(source, role, provider, subject, passwd string, want int) *db.User {
		t.Helper()
		name := fmt.Sprintf("%s-%s-%d", source, role, len(subject))
		body, err := json.Marshal(map[string]string{
			"username": name, "source": source, "role": role, "provider_id": provider, "subject": subject, "password": passwd,
		})
		if err != nil {
			t.Fatal(err)
		}
		call("POST", usersPath, admin, string(body), want)
		u, err := s.m.pg.GetUserByUsername(name)
		if err != nil || (u != nil) != (want == http.StatusCreated) {
			t.Fatalf("created user: %+v (%v)", u, err)
		}
		if u != nil {
			t.Cleanup(func() { _, _ = s.m.pg.Exec("DELETE FROM users WHERE id=$1", u.ID) })
		}
		return u
	}
	login := func(user, password string, want int) string {
		t.Helper()
		out := call("POST", "/api/auth/login", "", fmt.Sprintf(`{"username":%q,"password":%q}`, user, password), want)
		var result struct{ Token string }
		_ = json.Unmarshal([]byte(out), &result)
		return result.Token
	}

	call("GET", providersPath, "", "", 401)
	call("GET", providersPath, admin, "", 200)
	viewer := create("local", db.RoleViewer, "", "", password, 201)
	operator := create("local", db.RoleOperator, "", "", password, 201)
	viewerToken := login(viewer.Username, password, 200)
	operatorToken := login(operator.Username, password, 200)
	if out := call("GET", "/api/me", viewerToken, "", 200); !strings.Contains(out, `"role":"viewer"`) {
		t.Fatal("viewer role missing from principal response")
	}
	call("GET", "/api/tasks", viewerToken, "", 200)
	call("GET", "/api/settings/noise", viewerToken, "", 403)
	call("POST", "/api/tasks", viewerToken, `{}`, 403)
	call("GET", usersPath, viewerToken, "", 403)
	call("PUT", providersPath, operatorToken, `{}`, 403)
	call("PUT", "/api/settings", operatorToken, `{}`, 403)

	viewerPath := fmt.Sprintf("%s/%d", usersPath, viewer.ID)
	call("PATCH", viewerPath, admin, `{"role":"operator","disabled":false}`, 204)
	call("GET", "/api/me", viewerToken, "", 401)
	viewerToken = login(viewer.Username, password, 200)
	call("PATCH", viewerPath, admin, `{"role":"operator","disabled":true}`, 204)
	call("GET", "/api/me", viewerToken, "", 401)
	call("PATCH", viewerPath, admin, `{"role":"viewer","disabled":false}`, 204)

	call("PUT", viewerPath+"/password", admin, fmt.Sprintf(`{"password":%q}`, newPassword), 204)
	login(viewer.Username, password, 401)
	login(viewer.Username, newPassword, 200)
	call("GET", "/api/me", operatorToken, "", 200)

	call("PUT", providersPath, admin, `{"Origin":"https://console.example","LDAP":{"URL":"ldaps://directory.example","ProviderID":"staff","BaseDN":"dc=example","LoginAttribute":"uid"}}`, 200)
	external := create("ldap", db.RoleViewer, "ldap:staff", "test-entryUUID", "", 201)
	linked, err := s.m.pg.GetUserByIdentity("ldap:staff", "test-entryUUID")
	if err != nil || linked == nil || linked.ID != external.ID || linked.PasswordHash != "" {
		t.Fatal("external account was not linked to its immutable subject")
	}
	// Same subject with a different username must roll back account creation.
	create("ldap", db.RoleOperator, "ldap:staff", "test-entryUUID", "", 409)
}
