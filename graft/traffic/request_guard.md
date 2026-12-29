# traffic/request_guard.go

- requestGuard · struct · L20-L23 — requestGuard
- Requestheaders · method · L25-L40 — func (g *requestGuard) Requestheaders(f *mproxy.Flow)
- refusal · function · L42-L52 — func refusal(status int, why string) *mproxy.Response
- ambiguousHost · function · L58-L73 — func ambiguousHost(r *mproxy.Request) bool
- portOnly · function · L75-L80 — func portOnly(hostport string) string
- misdirected · function · L88-L101 — func misdirected(f *mproxy.Flow) bool
- sameHost · function · L105-L107 — func sameHost(a, b string) bool
- normalHost · function · L109-L115 — func normalHost(h string) string
- credentialRefusal · function · L119-L129 — func credentialRefusal(f *mproxy.Flow, rule int64) *mproxy.Response
