# cmd/artex-adb-relay/main.go

- main · function · L34-L69 — func main()
- validateListen · function · L71-L81 — func validateListen(addr string) error
- parseEndpoint · function · L83-L101 — func parseEndpoint(raw string) (netip.AddrPort, error)
- resolveProxy · function · L103-L126 — func resolveProxy(flagValue string, getenv func(string) string) (string, error)
- acceptLoop · function · L128-L136 — func acceptLoop(ln net.Listener, endpoint netip.AddrPort, proxyAddr string)
- handleConn · function · L138-L147 — func handleConn(client net.Conn, endpoint netip.AddrPort, proxyAddr string)
- relayBidirectional · function · L149-L162 — func relayBidirectional(client, upstream net.Conn)
