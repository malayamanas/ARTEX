# traffic/socks5_test.go

- startEchoServer · function · L24-L52 — func startEchoServer(t *testing.T, network, addr string) (net.Listener, *atomic.Int32)
- socks5BuildRequest · function · L54-L71 — func socks5BuildRequest(cmd byte, host string, port int) []byte
- socks5ReadReply · function · L73-L106 — func socks5ReadReply(t *testing.T, conn net.Conn) byte
- socks5DialNoAuth · function · L108-L135 — func socks5DialNoAuth(t *testing.T, proxyAddr, host string, port int) (net.Conn, byte)
- socks5DialUserPass · function · L137-L181 — func socks5DialUserPass(t *testing.T, proxyAddr, user, pass, host string, port int) (net.Conn, byte)
- waitForRawStreams · function · L183-L199 — func waitForRawStreams(t *testing.T, tr *Traffic, want int) []RawTCPStream
- TestSOCKS5FlagOffMeansNoListener · function · L201-L227 — func TestSOCKS5FlagOffMeansNoListener(t *testing.T)
- TestSOCKS5HandshakeSuccessAuthAndHalfCloseNoHTTPExchange · function · L229-L353 — func TestSOCKS5HandshakeSuccessAuthAndHalfCloseNoHTTPExchange(t *testing.T)
- fakeRemoteAddrConn · struct · L355-L358 — fakeRemoteAddrConn
- RemoteAddr · method · L360-L360 — func (f fakeRemoteAddrConn) RemoteAddr() net.Addr
- TestSOCKS5HandshakeFailuresUnsupportedCommandsAndMalformedInput · function · L362-L490 — func TestSOCKS5HandshakeFailuresUnsupportedCommandsAndMalformedInput(t *testing.T)
- TestSOCKS5DeniedTargetRefusedBeforeDial · function · L492-L534 — func TestSOCKS5DeniedTargetRefusedBeforeDial(t *testing.T)
- TestSOCKS5GovernorRefusalBeforeDial · function · L536-L582 — func TestSOCKS5GovernorRefusalBeforeDial(t *testing.T)
- TestSOCKS5ByteCapsTruncationAndBlobSpill · function · L584-L667 — func TestSOCKS5ByteCapsTruncationAndBlobSpill(t *testing.T)
- TestSOCKS5IPv4IPv6HostnameAndDNSFailure · function · L669-L764 — func TestSOCKS5IPv4IPv6HostnameAndDNSFailure(t *testing.T)
- TestSOCKS5ConcurrentStreamsMaxLimitAndIdleTimeout · function · L766-L844 — func TestSOCKS5ConcurrentStreamsMaxLimitAndIdleTimeout(t *testing.T)
- TestRawTCPAtomicBlobSpillConcurrent · function · L846-L895 — func TestRawTCPAtomicBlobSpillConcurrent(t *testing.T)
