# cmd/artex/main.go

- configSnapshot · struct · L41-L55 — configSnapshot
- logConfigSnapshot · function · L60-L67 — func logConfigSnapshot(s configSnapshot)
- printBanner · function · L86-L91 — func printBanner(addr string)
- main · function · L95-L102 — func main()
- flagWasSet · function · L105-L113 — func flagWasSet(name string) bool
- run · function · L115-L411 — func run() int
- shutdownContext · function · L416-L426 — func shutdownContext(signalCtx context.Context) (context.Context, context.CancelCauseFunc)
- envBool · function · L430-L436 — func envBool(name string, def bool) bool
- runExportEgressGuardScope · function · L441-L481 — func runExportEgressGuardScope(tasksCSV string, out io.Writer) int
- runRotateSecrets · function · L485-L531 — func runRotateSecrets(oldPath, newPath string) int
- envDuration · function · L535-L547 — func envDuration(name string, def time.Duration) time.Duration
