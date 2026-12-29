# agent/puct.go

- IntentPuctPath · function · L17-L31 — func IntentPuctPath(payload json.RawMessage, host, asset string) db.PuctPath
- IntentAssetIDs · function · L34-L34 — func IntentAssetIDs(intent *db.Node) []int64
- PuctSignalsOf · function · L39-L67 — func PuctSignalsOf(signals []PassiveSignalSummary) []db.PuctSignal
- SourceLeadSignals · function · L71-L77 — func SourceLeadSignals(as *db.AssetStore, taskID int64) []db.PuctSignal
- leadPuctSignals · function · L79-L89 — func leadPuctSignals(leads []sourceLead) []db.PuctSignal
