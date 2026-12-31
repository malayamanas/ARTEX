package server

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/crewjam/saml"
	"github.com/go-ldap/ldap/v3"
)

type directoryConfig struct {
	URL, BaseDN, BindDN, BindPassword, LoginAttribute, ProviderID string
}

type enterpriseConfig struct {
	Origin string
	LDAP   *directoryConfig
	SAML   bool
}

type enterpriseAuth struct {
	config    managedEnterpriseConfig
	origin    string
	directory *directoryConfig
	sp        *saml.ServiceProvider
	mu        sync.Mutex
	flows     map[string]samlFlow
}

type samlFlow struct {
	request, relay, subject string
	expires                 time.Time
}

func loadEnterprise(dir string) *enterpriseAuth {
	e := &enterpriseAuth{flows: make(map[string]samlFlow)}
	if dir == "" {
		return e
	}
	if managed, err := os.ReadFile(filepath.Join(dir, managedEnterpriseFile)); err == nil {
		var cfg managedEnterpriseConfig
		if json.Unmarshal(managed, &cfg) == nil {
			if loaded, err := compileEnterprise(cfg, true); err == nil {
				return loaded
			}
		}
		log.Print("[auth] invalid managed enterprise configuration, external login disabled")
		return e
	} else if !errors.Is(err, os.ErrNotExist) {
		log.Print("[auth] cannot read managed enterprise configuration, external login disabled")
		return e
	}
	f, err := os.Open(filepath.Join(dir, "enterprise-auth.json"))
	if errors.Is(err, os.ErrNotExist) {
		return e
	}
	var cfg enterpriseConfig
	if err == nil {
		defer f.Close()
		dec := json.NewDecoder(f)
		dec.DisallowUnknownFields()
		err = dec.Decode(&cfg)
	}
	if err != nil {
		log.Print("[auth] cannot load enterprise-auth.json, external login disabled")
		return e
	}
	managed := managedEnterpriseConfig{enterpriseConfig: cfg}
	if cfg.SAML {
		raw, _ := os.ReadFile(filepath.Join(dir, "saml-idp.xml"))
		managed.Metadata = string(raw)
	}
	loaded, err := compileEnterprise(managed, false)
	if err != nil {
		log.Printf("[auth] %v", err)
	}
	return loaded
}

func compileEnterprise(cfg managedEnterpriseConfig, strict bool) (*enterpriseAuth, error) {
	e := &enterpriseAuth{flows: make(map[string]samlFlow)}
	if cfg.Origin == "" && cfg.LDAP == nil && !cfg.SAML {
		return e, nil
	}
	origin := cfg.Origin
	originURL, err := url.Parse(origin)
	if err != nil || originURL.Scheme != "https" || originURL.Hostname() == "" || origin != "https://"+originURL.Host {
		return e, errors.New("enter an exact HTTPS origin without a path or trailing slash")
	}
	e.origin = origin
	var problems error
	if d := cfg.LDAP; d != nil {
		u, err := url.Parse(d.URL)
		if err == nil && u.Scheme == "ldaps" && u.Hostname() != "" && u.User == nil &&
			u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.Path == "" && strings.TrimSpace(d.BaseDN) != "" &&
			strings.TrimSpace(d.ProviderID) != "" && len(d.ProviderID) <= 128 &&
			(d.BindDN == "") == (d.BindPassword == "") && (d.LoginAttribute == "uid" || d.LoginAttribute == "sAMAccountName") {
			e.directory = d
			e.config.LDAP = d
		} else {
			problems = errors.New("LDAPS requires an ldaps:// server URL, provider ID, base DN, login attribute and paired bind credentials")
		}
	}
	if cfg.SAML {
		sp := compileSAML(origin, cfg.Metadata, strict)
		if sp != nil {
			e.sp = sp
			e.config.SAML = true
			e.config.Metadata = cfg.Metadata
		} else {
			problems = errors.Join(problems, errors.New("SAML requires IdP metadata with an entity ID, HTTPS Redirect endpoint and signing certificate"))
		}
	}
	e.config.Origin = origin
	return e, problems
}

func compileSAML(origin, metadata string, strict bool) *saml.ServiceProvider {
	var idp saml.EntityDescriptor
	if len(metadata) > 256<<10 || xml.Unmarshal([]byte(metadata), &idp) != nil || strings.TrimSpace(idp.EntityID) == "" || len(idp.EntityID) > 1024 {
		return nil
	}
	if strict && !hasSAMLSigningCert(idp) {
		return nil
	}
	acs, _ := url.Parse(origin + "/api/auth/saml/acs")
	meta, _ := url.Parse(origin + "/api/auth/saml/metadata")
	sp := &saml.ServiceProvider{
		EntityID: meta.String(), MetadataURL: *meta, AcsURL: *acs,
		IDPMetadata: &idp, AuthnNameIDFormat: saml.PersistentNameIDFormat,
	}
	dest, err := url.Parse(sp.GetSSOBindingLocation(saml.HTTPRedirectBinding))
	if err != nil || dest.Scheme != "https" || dest.Hostname() == "" || dest.User != nil {
		return nil
	}
	return sp
}

// Search with a read-only account (or anonymously), then verify the password
// against the returned DN. Identity links use immutable IDs, never usernames.
func (d *directoryConfig) authenticate(name, password string) string {
	if !possibleUsername(name) || password == "" || len(password) > 4096 || strings.ContainsRune(password, 0) {
		return ""
	}
	u, _ := url.Parse(d.URL)
	c, err := ldap.DialURL(d.URL, ldap.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}), ldap.DialWithTLSConfig(&tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12}))
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetTimeout(5 * time.Second)
	return d.verify(c, name, password)
}

type directoryClient interface {
	Bind(string, string) error
	Search(*ldap.SearchRequest) (*ldap.SearchResult, error)
}

func (d *directoryConfig) verify(c directoryClient, name, password string) string {
	if d.BindDN != "" && c.Bind(d.BindDN, d.BindPassword) != nil {
		return ""
	}
	attr := "entryUUID"
	if d.LoginAttribute == "sAMAccountName" {
		attr = "objectGUID"
	}
	filter := "(" + d.LoginAttribute + "=" + ldap.EscapeFilter(name) + ")"
	result, err := c.Search(ldap.NewSearchRequest(d.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, 5, false, filter, []string{attr}, nil))
	if err != nil || len(result.Entries) != 1 {
		return ""
	}
	entry := result.Entries[0]
	ids := entry.GetEqualFoldRawAttributeValues(attr)
	if entry.DN == "" || len(ids) != 1 || len(ids[0]) == 0 || c.Bind(entry.DN, password) != nil {
		return ""
	}
	if attr == "objectGUID" {
		return hex.EncodeToString(ids[0])
	}
	return string(ids[0])
}

const flowCookie = "__Host-ps-saml"

// Each opaque browser cookie permits exactly one transition. No token or
// assertion travels in a redirect URL. Pending flows expire on restart.
func (e *enterpriseAuth) put(w http.ResponseWriter, f samlFlow) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	for k, v := range e.flows {
		if !now.Before(v.expires) {
			delete(e.flows, k)
		}
	}
	if len(e.flows) >= 2048 {
		return false
	}
	key := rand.Text()
	ttl := 300
	mode := http.SameSiteNoneMode
	if f.subject != "" {
		ttl = 60
		mode = http.SameSiteLaxMode
	}
	f.expires = now.Add(time.Duration(ttl) * time.Second)
	e.flows[key] = f
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: key, Path: "/", Secure: true, HttpOnly: true, SameSite: mode, MaxAge: ttl})
	return true
}
func (e *enterpriseAuth) take(r *http.Request) samlFlow {
	c, err := r.Cookie(flowCookie)
	if err != nil {
		return samlFlow{}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	f := e.flows[c.Value]
	delete(e.flows, c.Value)
	if time.Now().Before(f.expires) {
		return f
	}
	return samlFlow{}
}

func (s *Server) samlMetadata(w http.ResponseWriter, r *http.Request) {
	e := s.activeEnterprise()
	if e == nil || e.sp == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml")
	_ = xml.NewEncoder(w).Encode(e.sp.Metadata())
}

func (s *Server) samlStart(w http.ResponseWriter, r *http.Request) {
	e := s.activeEnterprise()
	if e == nil || e.sp == nil {
		http.NotFound(w, r)
		return
	}
	if r.Header.Get("Origin") != e.origin {
		writeErr(w, 403, "Invalid origin")
		return
	}
	if s.loginLimit.allow(clientIP(r, s.trustedProxies)) > 0 {
		writeErr(w, 429, "Too many login attempts")
		return
	}
	sp := e.sp
	req, err := sp.MakeAuthenticationRequest(sp.GetSSOBindingLocation(saml.HTTPRedirectBinding), saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err == nil {
		f := samlFlow{request: req.ID, relay: rand.Text()}
		dest, err := req.Redirect(f.relay, sp)
		if err == nil && e.put(w, f) {
			w.Header().Set("Cache-Control", "no-store")
			writeJSON(w, 200, map[string]string{"url": dest.String()})
			return
		}
	}
	writeErr(w, 503, "SSO unavailable")
}

func (s *Server) samlACS(w http.ResponseWriter, r *http.Request) {
	e := s.activeEnterprise()
	if e == nil || e.sp == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	f := e.take(r)
	if f.request != "" && r.URL.RawQuery == "" && r.ParseForm() == nil &&
		r.PostForm.Get("RelayState") == f.relay && r.Form.Get("SAMLart") == "" && len(r.PostForm["SAMLResponse"]) == 1 {
		a, err := e.sp.ParseResponse(r, []string{f.request})
		if err == nil && a != nil && a.Subject != nil && a.Subject.NameID != nil && len(a.AuthnStatements) > 0 {
			id := a.Subject.NameID
			if id.Format == string(saml.PersistentNameIDFormat) &&
				strings.TrimSpace(id.Value) != "" && e.put(w, samlFlow{subject: id.Value}) {
				http.Redirect(w, r, "/login?sso=finish", http.StatusSeeOther)
				return
			}
		}
	}
	http.Redirect(w, r, "/login?sso=failed", http.StatusSeeOther)
}

func (s *Server) externalLogin(w http.ResponseWriter, r *http.Request, method, name, password string, version int64) {
	e := s.activeEnterprise()
	denied := func() { writeErr(w, 401, "Incorrect username or password") }
	if e == nil || e.origin == "" || r.Header.Get("Origin") != e.origin {
		denied()
		return
	}
	var provider, subject string
	switch method {
	case db.UserSourceLDAP:
		if d := e.directory; d != nil {
			provider = "ldap:" + d.ProviderID
			subject = d.authenticate(name, password)
		}
	case db.UserSourceSAML:
		if e.sp != nil {
			provider = "saml:" + e.sp.IDPMetadata.EntityID
			subject = e.take(r).subject
		}
	}
	if subject == "" || e != s.activeEnterprise() {
		denied()
		return
	}
	pg, ok := s.sessionStore().(interface {
		GetUserByIdentity(string, string) (*db.User, error)
	})
	if !ok {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	u, err := pg.GetUserByIdentity(provider, subject)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if u == nil || u.IsBreakGlass || u.Source != method {
		denied()
		return
	}
	token, err := s.issueSession(r, u, version)
	if err != nil {
		issueSessionFailed(w, err)
		return
	}
	s.loginLimit.reset(clientIP(r, s.trustedProxies))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"token": token})
}
