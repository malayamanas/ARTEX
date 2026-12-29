# agent/observation_blindspots.go

- ObservationBlindspot · struct · L25-L35 — ObservationBlindspot
- observationScopeKey · function · L43-L55 — func observationScopeKey(scope *FactObservationScope) (string, bool)
- observationBlindspots · function · L62-L65 — func observationBlindspots(ts *db.ExplorationStore, limit int) []ObservationBlindspot
- collectObservationBlindspots · function · L67-L76 — func collectObservationBlindspots(ts *db.ExplorationStore, limit int) ([]ObservationBlindspot, int)
- collectObservationBlindspotsFromNodes · function · L78-L150 — func collectObservationBlindspotsFromNodes(facts []*db.Node, limit int) ([]ObservationBlindspot, int)
- formatObservationBlindspotLine · function · L152-L210 — func formatObservationBlindspotLine(b ObservationBlindspot) string
- truncateScopeRunes · function · L212-L224 — func truncateScopeRunes(s string, maxRunes int) (string, bool)
- truncateScopeUTF8Bytes · function · L226-L242 — func truncateScopeUTF8Bytes(s string, maxBytes int) string
- renderObservationBlindspots · function · L244-L246 — func renderObservationBlindspots(items []ObservationBlindspot, env dataEnvelope) string
- renderObservationBlindspotsWithOmitted · function · L248-L316 — func renderObservationBlindspotsWithOmitted(items []ObservationBlindspot, omittedItems int, env dataEnvelope) string
- observationBlindspotBlock · function · L318-L321 — func observationBlindspotBlock(ts *db.ExplorationStore, env dataEnvelope) string
