# agent/scan_ingest_tool.go

- openScanOutputFromWorkRoot · function · L38-L92 — func openScanOutputFromWorkRoot(w *workRoot, path string) (*os.File, error)
- openScanOutput · function · L97-L115 — func openScanOutput(root, path string) (*os.File, error)
- openScanOutputInBase · function · L117-L136 — func openScanOutputInBase(base, dir, path string) (f *os.File, err error)
- ingestScanOutput · method · L143-L164 — func (t *ToolSet) ingestScanOutput() actool.CoreTool
- runScanIngest · method · L166-L231 — func (t *ToolSet) runScanIngest(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- recordScanFacts · method · L238-L276 — func (t *ToolSet) recordScanFacts(facts []factItem) (written, existing int, errs []string, err error)
