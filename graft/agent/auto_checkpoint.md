# agent/auto_checkpoint.go

- CheckpointUnfinished · method · L47-L94 — func (w *Worker) CheckpointUnfinished(ts *db.ExplorationStore, taskID, intentID int64, stop string) (int64, error)
- autoCheckpointText · function · L96-L113 — func autoCheckpointText(stop, dir string, files []string, more bool, calls []string) string
- isAutoCheckpoint · function · L115-L120 — func isAutoCheckpoint(n *db.Node) bool
- holdsCheckpoint · function · L124-L131 — func holdsCheckpoint(n *db.Node) bool
- lastWorkCalls · function · L135-L146 — func lastWorkCalls(ts *db.ExplorationStore, intentID int64) ([]string, error)
- recordedCall · struct · L155-L159 — recordedCall
- eachRecordedCall · function · L164-L224 — func eachRecordedCall(ts *db.ExplorationStore, intentID int64, visit func(recordedCall) bool) error
- platformRecordTools · function · L228-L238 — func platformRecordTools() map[string]bool
- describeCall · function · L243-L256 — func describeCall(name string, input []byte) string
- checkpointPiece · function · L260-L276 — func checkpointPiece(s string, limit int) string
- leftFiles · function · L282-L327 — func leftFiles(base, runDir string) (files []string, more bool)
- left · struct · L283-L287 — left
- withoutCheckpointOnly · function · L331-L340 — func withoutCheckpointOnly(ts *db.ExplorationStore, rows []db.FactOnlyIntent) []db.FactOnlyIntent
