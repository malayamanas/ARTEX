# cmd/artex-runner/main.go

- envOr · function · L24-L29 — func envOr(k, def string) string
- parseWorkerMemoryMiB · function · L33-L48 — func parseWorkerMemoryMiB(v string) int64
- parseDNSList · function · L54-L68 — func parseDNSList(v string) []string
- validExtraHostName · function · L70-L92 — func validExtraHostName(host string) bool
- validExtraHostAddress · function · L94-L100 — func validExtraHostAddress(address string) bool
- parseExtraHosts · function · L102-L124 — func parseExtraHosts(v, captureUpstream string) []string
- envBool · function · L127-L133 — func envBool(k string) bool
- envInt · function · L136-L142 — func envInt(k string) int
- logLandlockState · function · L147-L158 — func logLandlockState(mode string)
- buildBackend · function · L162-L255 — func buildBackend() (sandbox.Backend, error)
- runnerToken · function · L259-L268 — func runnerToken() (string, error)
- main · function · L270-L314 — func main()
