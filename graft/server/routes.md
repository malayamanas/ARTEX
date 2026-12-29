# server/routes.go

- apiMux · struct · L13-L16 — apiMux
- newAPIMux · function · L18-L20 — func newAPIMux() *apiMux
- handle · method · L23-L29 — func (s *Server) handle(mux *apiMux, pattern string, p perm.Perm, h http.HandlerFunc)
- requirePerm · method · L43-L64 — func (s *Server) requirePerm(mux *apiMux) http.Handler
