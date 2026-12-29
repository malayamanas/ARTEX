# mcphttp/ssrf.go

- allowLocalTargets · function · L25-L28 — func allowLocalTargets() bool
- isBlockedDialIP · function · L54-L90 — func isBlockedDialIP(ip net.IP) bool
- dialAllowed · function · L95-L100 — func dialAllowed(ip net.IP, allowLocal bool) bool
- blockInternalDial · function · L104-L117 — func blockInternalDial(_, address string, _ syscall.RawConn) error
- mcpTransport · function · L122-L140 — func mcpTransport(insecure bool) *http.Transport
