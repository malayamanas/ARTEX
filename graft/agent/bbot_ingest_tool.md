# agent/bbot_ingest_tool.go

- readBbotJSONL · function · L26-L28 — func readBbotJSONL(r io.Reader) (bbotIngest, error)
- bbotIntelFact · function · L32-L45 — func bbotIntelFact(ev bbotEvent) factItem
- openBbotOutput · function · L52-L62 — func openBbotOutput(base, dir, p string) (f *os.File, err error)
- openBbotOutputIn · function · L64-L90 — func openBbotOutputIn(base, dir, p string) (*os.File, error)
- ingestBbot · method · L97-L117 — func (t *ToolSet) ingestBbot() actool.CoreTool
- runIngestBbot · method · L119-L173 — func (t *ToolSet) runIngestBbot(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
