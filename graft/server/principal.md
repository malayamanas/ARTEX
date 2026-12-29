# server/principal.go

- AuthMethod · type · L11-L11 — AuthMethod string
- Principal · struct · L29-L38 — Principal
- principalKey · struct · L42-L42 — principalKey
- withPrincipal · function · L45-L47 — func withPrincipal(r *http.Request, p Principal) *http.Request
- requestPrincipal · function · L52-L55 — func requestPrincipal(r *http.Request) (Principal, bool)
- authenticate · method · L72-L78 — func (s *Server) authenticate(r *http.Request) (Principal, error)
- writeAuthError · function · L83-L92 — func writeAuthError(w http.ResponseWriter, err error)
- meResponse · struct · L96-L102 — meResponse
- me · method · L110-L124 — func (s *Server) me(w http.ResponseWriter, r *http.Request)
