# traffic/pace_test.go

- startProxy · function · L25-L58 — func startProxy(t *testing.T, extra ...mproxy.Addon) (*Traffic, *sink, string)
- TestTrafficCloseReleasesRecordingPort · function · L62-L75 — func TestTrafficCloseReleasesRecordingPort(t *testing.T)
- proxyClient · function · L79-L91 — func proxyClient(t *testing.T, tr *Traffic, proxyURL string) *http.Client
- probe · struct · L94-L98 — probe
- Requestheaders · method · L100-L107 — func (p *probe) Requestheaders(f *mproxy.Flow)
- get · function · L109-L120 — func get(t *testing.T, c *http.Client, u string)
- markedCount · function · L122-L126 — func markedCount(s *sink) int
- hostRPM · function · L128-L135 — func hostRPM(host string) int
- TestBashPacingThroughProxy · function · L141-L232 — func TestBashPacingThroughProxy(t *testing.T)
- TestBashPacingOff · function · L235-L249 — func TestBashPacingOff(t *testing.T)
- TestSinkStripsAndMarks · function · L253-L282 — func TestSinkStripsAndMarks(t *testing.T)
