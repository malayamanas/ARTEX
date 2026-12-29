# traffic/rewrite/matchers_export.go

- CompiledMatchers · struct · L15-L17 — CompiledMatchers
- CompileMatchers · function · L20-L29 — func CompileMatchers(phase Phase, m Matchers) (*CompiledMatchers, error)
- validatePhaseErr · function · L31-L34 — func validatePhaseErr(phase Phase) error
- MatchHead · method · L37-L42 — func (cm *CompiledMatchers) MatchHead(req Request, resp Response) bool
- MatchBody · method · L45-L50 — func (cm *CompiledMatchers) MatchBody(req Request, resp Response) bool
- ValidateHeaderTarget · function · L54-L54 — func ValidateHeaderTarget(name string) (string, error)
- ValidateHeaderValue · function · L57-L57 — func ValidateHeaderValue(v string) error
- ValidToken · function · L60-L60 — func ValidToken(s string) bool
- ParsePathQuery · function · L63-L63 — func ParsePathQuery(s string) (*url.URL, bool)
- BodyAllowedForStatus · function · L66-L66 — func BodyAllowedForStatus(status int) bool
- BodyDependentHeaders · function · L69-L69 — func BodyDependentHeaders() []string
- SHA256Hex · function · L72-L72 — func SHA256Hex(b []byte) string
- Fingerprint · function · L76-L83 — func Fingerprint(key, b []byte) string
- HasConnectionHeader · function · L86-L88 — func HasConnectionHeader(h http.Header, canonicalName string) bool
