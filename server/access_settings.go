package server

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/Autumn-27/artex/db"
	"github.com/crewjam/saml"
	"golang.org/x/crypto/bcrypt"
)

const managedEnterpriseFile = "enterprise-auth-managed.json"

// A single private file keeps settings and IdP metadata consistent across restarts.
type managedEnterpriseConfig struct {
	enterpriseConfig
	Metadata string
}

func (s *Server) activeEnterprise() *enterpriseAuth {
	if managed := s.enterpriseManaged.Load(); managed != nil {
		return managed
	}
	return s.enterprise
}

func hasSAMLSigningCert(idp saml.EntityDescriptor) bool {
	for _, descriptor := range idp.IDPSSODescriptors {
		for _, key := range descriptor.KeyDescriptors {
			if key.Use != "" && key.Use != "signing" {
				continue
			}
			for _, certificate := range key.KeyInfo.X509Data.X509Certificates {
				raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(certificate.Data), ""))
				if err == nil {
					if _, err := x509.ParseCertificate(raw); err == nil {
						return true
					}
				}
			}
		}
	}
	return false
}

func (e *enterpriseAuth) providerID(source string) string {
	if e != nil {
		switch source {
		case db.UserSourceLDAP:
			if e.directory != nil {
				return "ldap:" + e.directory.ProviderID
			}
		case db.UserSourceSAML:
			if e.sp != nil {
				return "saml:" + e.sp.IDPMetadata.EntityID
			}
		}
	}
	return ""
}

func writeEnterpriseSettings(w http.ResponseWriter, e *enterpriseAuth) {
	var cfg managedEnterpriseConfig
	var passwordSet bool
	if e != nil {
		cfg = e.config
		if cfg.LDAP != nil {
			directory := *cfg.LDAP
			passwordSet = directory.BindPassword != ""
			directory.BindPassword = ""
			cfg.LDAP = &directory
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, struct {
		managedEnterpriseConfig
		BindPasswordSet bool
		SAMLProviderID  string
	}{cfg, passwordSet, e.providerID(db.UserSourceSAML)})
}

func (s *Server) getEnterpriseSettings(w http.ResponseWriter, _ *http.Request) {
	writeEnterpriseSettings(w, s.activeEnterprise())
}

func (s *Server) putEnterpriseSettings(w http.ResponseWriter, r *http.Request) {
	var cfg managedEnterpriseConfig
	r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		writeErr(w, 400, "Invalid enterprise settings")
		return
	}
	cfg.Origin = strings.TrimSpace(cfg.Origin)
	if !cfg.SAML {
		cfg.Metadata = ""
	}
	s.enterpriseManageMu.Lock()
	defer s.enterpriseManageMu.Unlock()
	if d := cfg.LDAP; d != nil {
		d.URL = strings.TrimSpace(d.URL)
		d.ProviderID = strings.TrimSpace(d.ProviderID)
		d.BaseDN = strings.TrimSpace(d.BaseDN)
		d.BindDN = strings.TrimSpace(d.BindDN)
		if current := s.activeEnterprise(); d.BindPassword == "" && d.BindDN != "" && current != nil {
			if old := current.directory; old != nil && old.BindDN == d.BindDN && old.URL == d.URL && old.ProviderID == d.ProviderID {
				d.BindPassword = old.BindPassword
			}
		}
	}
	e, err := compileEnterprise(cfg, true)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := saveEnterpriseSettings(s.enterpriseKeyDir, e.config); err != nil {
		writeErr(w, 500, "Could not save enterprise settings")
		return
	}
	s.enterpriseManaged.Store(e)
	writeEnterpriseSettings(w, e)
}

func saveEnterpriseSettings(dir string, cfg managedEnterpriseConfig) error {
	if dir == "" {
		return errors.New("enterprise settings require a private key directory")
	}
	f, err := os.CreateTemp(dir, ".enterprise-auth-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(cfg)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, managedEnterpriseFile))
}

func (s *Server) listManagedUsers(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	users, err := pg.ListManagedUsers(r.Context())
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, users)
}

func (s *Server) createManagedUser(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		Source      string `json:"source"`
		Role        string `json:"role"`
		Subject     string `json:"subject"`
		ProviderID  string `json:"provider_id"`
	}
	if decode(w, r, &req) != nil || !db.ValidUserRole(req.Role) || !possibleUsername(strings.TrimSpace(req.Username)) ||
		len(req.DisplayName) > 512 || strings.IndexFunc(req.DisplayName, unicode.IsControl) >= 0 {
		writeErr(w, 400, "Enter a valid username, display name and role")
		return
	}
	user := db.NewUser{Username: req.Username, Source: req.Source, DisplayName: strings.TrimSpace(req.DisplayName)}
	switch req.Source {
	case db.UserSourceLocal:
		if req.ProviderID != "" || req.Subject != "" {
			writeErr(w, 400, "A local account uses a password")
			return
		}
		if msg := validatePassword(req.Password); msg != "" {
			writeErr(w, 400, msg)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeErr(w, 500, "Could not set the password")
			return
		}
		user.PasswordHash = string(hash)
	case db.UserSourceSAML, db.UserSourceLDAP:
		s.enterpriseManageMu.Lock()
		defer s.enterpriseManageMu.Unlock()
		e := s.activeEnterprise()
		provider := e.providerID(req.Source)
		if provider == "" || provider != req.ProviderID {
			writeErr(w, 409, "The identity provider changed or is disabled. Reload the provider settings.")
			return
		}
		if req.Password != "" || !validIdentitySubject(e, req.Source, req.Subject) {
			writeErr(w, 400, "Enter the provider's immutable identity subject")
			return
		}
	default:
		writeErr(w, 400, "Select a sign-in method")
		return
	}
	if err := pg.ProvisionUser(r.Context(), user, req.Role, req.ProviderID, req.Subject); err != nil {
		switch {
		case errors.Is(err, db.ErrUsernameTaken), errors.Is(err, db.ErrIdentityLinked):
			writeErr(w, 409, err.Error())
		case errors.Is(err, db.ErrUserInvalid):
			writeErr(w, 400, err.Error())
		default:
			writeErr(w, 503, errDataSourceUnavailable)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func validIdentitySubject(e *enterpriseAuth, source, subject string) bool {
	if strings.TrimSpace(subject) == "" || len(subject) > 1024 || strings.IndexFunc(subject, unicode.IsControl) >= 0 {
		return false
	}
	if source == db.UserSourceLDAP && e.directory.LoginAttribute == "sAMAccountName" {
		raw, err := hex.DecodeString(subject)
		return err == nil && len(raw) == 16 && strings.ToLower(subject) == subject
	}
	return true
}

func managedAccountTarget(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, 400, "Invalid account ID")
		return 0, false
	}
	if p, _ := requestPrincipal(r); id == p.UserID {
		writeErr(w, 403, "Use the personal password settings to change your own credentials. Another administrator can change your access.")
		return 0, false
	}
	return id, true
}

func (s *Server) updateManagedUser(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	id, ok := managedAccountTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Role     string `json:"role"`
		Disabled *bool  `json:"disabled"`
	}
	if decode(w, r, &req) != nil || !db.ValidUserRole(req.Role) || req.Disabled == nil {
		writeErr(w, 400, "Select a valid role and account status")
		return
	}
	updated, err := pg.UpdateManagedUser(r.Context(), id, req.Role, *req.Disabled)
	s.finishAccountUpdate(w, updated, err)
}

func (s *Server) resetManagedUserPassword(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	id, ok := managedAccountTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if decode(w, r, &req) != nil {
		writeErr(w, 400, "Invalid password input")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Could not set the password")
		return
	}
	updated, err := pg.ResetManagedPassword(r.Context(), id, string(hash), nil)
	s.finishAccountUpdate(w, updated, err)
}

func (s *Server) finishAccountUpdate(w http.ResponseWriter, updated bool, err error) {
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if !updated {
		writeErr(w, 404, "No editable account matches this request")
		return
	}
	s.sessCache.revokedAll()
	w.WriteHeader(http.StatusNoContent)
}
