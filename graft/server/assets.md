# server/assets.go

- companyScopeInputs · type · L17-L17 — companyScopeInputs []db.ScopeInput
- decodeCompanyMutationRequest · function · L21-L33 — func decodeCompanyMutationRequest(w http.ResponseWriter, r *http.Request, value any) bool
- UnmarshalJSON · method · L35-L55 — func (items *companyScopeInputs) UnmarshalJSON(data []byte) error
- assetStore · method · L58-L63 — func (s *Server) assetStore() *db.AssetStore
- companyStore · method · L66-L71 — func (s *Server) companyStore() *db.CompanyStore
- companyHosts · method · L76-L98 — func (s *Server) companyHosts(id int64) ([]string, error)
- listCompanies · method · L104-L116 — func (s *Server) listCompanies(w http.ResponseWriter, r *http.Request)
- createCompany · method · L122-L171 — func (s *Server) createCompany(w http.ResponseWriter, r *http.Request)
- getCompany · method · L177-L203 — func (s *Server) getCompany(w http.ResponseWriter, r *http.Request)
- addCompanyScope · method · L209-L270 — func (s *Server) addCompanyScope(w http.ResponseWriter, r *http.Request)
- deleteCompany · method · L276-L320 — func (s *Server) deleteCompany(w http.ResponseWriter, r *http.Request)
- reattribute · method · L326-L337 — func (s *Server) reattribute(w http.ResponseWriter, r *http.Request)
- listAssets · method · L348-L422 — func (s *Server) listAssets(w http.ResponseWriter, r *http.Request)
- assetCounts · method · L428-L446 — func (s *Server) assetCounts(w http.ResponseWriter, r *http.Request)
- deleteAssets · method · L452-L475 — func (s *Server) deleteAssets(w http.ResponseWriter, r *http.Request)
- insertAssets · method · L481-L587 — func (s *Server) insertAssets(w http.ResponseWriter, r *http.Request)
- result · struct · L533-L537 — result
- errEntry · struct · L538-L541 — errEntry
