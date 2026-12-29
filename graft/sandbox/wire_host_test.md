# sandbox/wire_host_test.go

- wireOrigin · function · L20-L47 — func wireOrigin(t *testing.T) (addr string, seen chan string)
- serveWire · function · L50-L59 — func serveWire(t *testing.T, p *EgressProxy) string
- dialWire · function · L61-L70 — func dialWire(t *testing.T, addr string) net.Conn
- TestPlainHTTPKeepsTheHostHeader · function · L74-L150 — func TestPlainHTTPKeepsTheHostHeader(t *testing.T)
- TestPlainHTTPHostRefusals · function · L154-L185 — func TestPlainHTTPHostRefusals(t *testing.T)
- TestHostOverrideDoesNotWidenTheScope · function · L190-L231 — func TestHostOverrideDoesNotWidenTheScope(t *testing.T)
- TestPartialHeadOnAKeptConnectionTimesOut · function · L236-L280 — func TestPartialHeadOnAKeptConnectionTimesOut(t *testing.T)
- TestConnectThroughAWireConn · function · L283-L339 — func TestConnectThroughAWireConn(t *testing.T)
- TestWireConnStaysSmall · function · L342-L373 — func TestWireConnStaysSmall(t *testing.T)
- TestCaptureMarkerNamesTheHost · function · L375-L388 — func TestCaptureMarkerNamesTheHost(t *testing.T)
- TestChainedRequestCarriesTheHostInItsMarker · function · L391-L416 — func TestChainedRequestCarriesTheHostInItsMarker(t *testing.T)
- TestClosingAnswerHasOneConnectionHeader · function · L419-L443 — func TestClosingAnswerHasOneConnectionHeader(t *testing.T)
- TestDirectLegTakesTheHostFromTheRecorder · function · L448-L509 — func TestDirectLegTakesTheHostFromTheRecorder(t *testing.T)
- TestListenAndServeKeepsTheHostHeader · function · L512-L544 — func TestListenAndServeKeepsTheHostHeader(t *testing.T)
