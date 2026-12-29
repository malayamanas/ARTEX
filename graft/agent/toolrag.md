# agent/toolrag.go

- OperatorTool · function · L47-L47 — func OperatorTool(t actool.CoreTool) actool.CoreTool
- operatorTool · struct · L49-L49 — operatorTool
- AcceptsRawInput · method · L53-L56 — func (o *operatorTool) AcceptsRawInput() bool
- toolQueryKey · struct · L58-L58 — toolQueryKey
- WithToolQuery · function · L62-L64 — func WithToolQuery(ctx context.Context, q string) context.Context
- ToolScorer · type · L68-L68 — ToolScorer func(query string, tools []actool.CoreTool) ([]float64, error)
- projectTools · function · L74-L98 — func projectTools(query string, tools []actool.CoreTool, keep map[string]bool, k int, score ToolScorer) (out []actool.CoreTool, projected bool, err error)
- rankTools · function · L101-L124 — func rankTools(query string, tools []actool.CoreTool, score ToolScorer) ([]actool.CoreTool, error)
- bm25Score · function · L128-L167 — func bm25Score(query string, tools []actool.CoreTool) ([]float64, error)
- tokenize · function · L170-L174 — func tokenize(s string) []string
- toolRAGKeep · function · L180-L192 — func toolRAGKeep(deferred []string) map[string]bool
- applyToolRAG · function · L195-L225 — func applyToolRAG(ctx context.Context, agentKey string, tools []actool.CoreTool, deferred []string, score ToolScorer) []actool.CoreTool
