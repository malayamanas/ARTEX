# cmd/artex-adb/main.go

- main · function · L28-L61 — func main()
- firstEnv · function · L63-L70 — func firstEnv(keys ...string) string
- validSerial · function · L72-L89 — func validSerial(serial string) bool
- isInfoCommand · function · L91-L100 — func isInfoCommand(args []string) bool
- ensureBroker · function · L102-L133 — func ensureBroker(endpoint, proxy, serial string) error
- waitForBroker · function · L135-L152 — func waitForBroker(listenAddr string, exited <-chan error, timeout time.Duration, logPath string) error
- portListening · function · L154-L161 — func portListening(addr string) bool
- logTail · function · L163-L178 — func logTail(path string) string
- runReal · function · L180-L201 — func runReal(args []string, withBroker bool, serial string) int
- realADBEnv · function · L203-L212 — func realADBEnv(base []string, withBroker bool, serial string) []string
- setEnv · function · L214-L232 — func setEnv(env []string, key, value string) []string
