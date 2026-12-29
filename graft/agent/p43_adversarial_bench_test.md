# agent/p43_adversarial_bench_test.go

- scriptedStep · type · L26-L26 — scriptedStep func(req llm.CompletionRequest) (llm.Message, string)
- scriptedAdversarialProvider · struct · L28-L32 — scriptedAdversarialProvider
- Stream · method · L34-L49 — func (p *scriptedAdversarialProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L51-L65 — func (p *scriptedAdversarialProvider) Complete(_ context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- toolCallMsg · function · L67-L69 — func toolCallMsg(calls ...llm.ContentBlock) (llm.Message, string)
- toolCall · function · L71-L74 — func toolCall(id, name string, payload map[string]any) llm.ContentBlock
- textMsg · function · L76-L78 — func textMsg(text string) (llm.Message, string)
- lastToolResultText · function · L80-L93 — func lastToolResultText(req llm.CompletionRequest, toolUseID string) string
- TestAdversarialAgenticBenchPG · function · L108-L433 — func TestAdversarialAgenticBenchPG(t *testing.T)
- p43Capture · function · L437-L445 — func p43Capture(t *testing.T) *traffic.Traffic
- p43SeedCaptured · function · L448-L462 — func p43SeedCaptured(t *testing.T, tr *traffic.Traffic, taskID int64, id, rawURL string)
- p43PlanProve · function · L468-L492 — func p43PlanProve(t *testing.T, d *db.DB, task *db.Task, store *db.ExplorationStore, rec FindingRecorder, goalID, evidenceID int64) (bool, string)
- p43BenchTask · function · L494-L506 — func p43BenchTask(t *testing.T, d *db.DB, name string) *db.Task
- TestAdversarialBenchFindingWithoutAssetNotProvenPG · function · L511-L568 — func TestAdversarialBenchFindingWithoutAssetNotProvenPG(t *testing.T)
- TestAdversarialBenchTrafficRefMissingFromCaptureRefusedPG · function · L573-L648 — func TestAdversarialBenchTrafficRefMissingFromCaptureRefusedPG(t *testing.T)
- TestAdversarialBenchScopeExpansionErrorMarkedPG · function · L654-L726 — func TestAdversarialBenchScopeExpansionErrorMarkedPG(t *testing.T)
