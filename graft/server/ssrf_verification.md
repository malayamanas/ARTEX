# server/ssrf_verification.go

- validateSSRFVerificationURL · function · L20-L77 — func validateSSRFVerificationURL(raw string) error
- getSSRFVerification · method · L79-L86 — func (s *Server) getSSRFVerification(w http.ResponseWriter, r *http.Request)
- putSSRFVerification · method · L88-L105 — func (s *Server) putSSRFVerification(w http.ResponseWriter, r *http.Request)
- ssrfVerificationGuidance · function · L107-L121 — func ssrfVerificationGuidance(pg *db.DB) string
