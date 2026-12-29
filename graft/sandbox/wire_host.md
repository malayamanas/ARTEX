# sandbox/wire_host.go

- wireListener · struct · L24-L24 — wireListener
- Accept · method · L26-L32 — func (l wireListener) Accept() (net.Conn, error)
- wireConnKey · struct · L34-L34 — wireConnKey
- withWireConn · function · L37-L42 — func withWireConn(ctx context.Context, c net.Conn) context.Context
- wireConn · struct · L48-L54 — wireConn
- Read · method · L56-L66 — func (c *wireConn) Read(p []byte) (int, error)
- stop · method · L69-L73 — func (c *wireConn) stop()
- next · method · L79-L104 — func (c *wireConn) next(r *http.Request) (host []string, last bool, err error)
- hostOverride · function · L110-L128 — func hostOverride(w http.ResponseWriter, r *http.Request) (string, error)
- recorderHost · function · L132-L146 — func recorderHost(proxyAuthorization string) string
