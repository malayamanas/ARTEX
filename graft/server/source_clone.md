# server/source_clone.go

- validPinHost · function · L59-L64 — func validPinHost(host string) bool
- gitResolvePinSupported · function · L70-L85 — func gitResolvePinSupported(versionOutput string) bool
- gitSupportsResolvePin · function · L88-L91 — func gitSupportsResolvePin(ctx context.Context) bool
- validateRepoURL · function · L98-L126 — func validateRepoURL(raw string) (*url.URL, error)
- cloneArgs · function · L133-L158 — func cloneArgs(validatedURL, dest string, extraConfig ...string) []string
- hostAuthorized · function · L162-L170 — func hostAuthorized(host string, authorized []string) bool
- resolveHostPublic · function · L177-L203 — func resolveHostPublic(host string) (netip.Addr, error)
- cloneRepo · function · L218-L312 — func cloneRepo(ctx context.Context, rawURL, dest string, authorizedHosts []string) (err error)
- dirSize · function · L317-L332 — func dirSize(root string) (bytes int64, entries int)
- randHex · function · L335-L339 — func randHex(n int) string
- cloneIngestSource · method · L347-L421 — func (s *Server) cloneIngestSource(w http.ResponseWriter, r *http.Request)
