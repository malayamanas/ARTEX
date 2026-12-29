# agent/coverage_frontier.go

- loadCoverageFrontier · method · L18-L27 — func (t *ToolSet) loadCoverageFrontier(topN int) (*db.CoverageFrontierReport, error)
- loadWorkerCoverageFrontier · method · L29-L37 — func (t *ToolSet) loadWorkerCoverageFrontier(topN int) (*db.CoverageFrontierReport, error)
- workerCoverageFrontierBlock · method · L43-L52 — func (t *ToolSet) workerCoverageFrontierBlock(env dataEnvelope) string
- renderWorkerCoverageFrontier · function · L54-L90 — func renderWorkerCoverageFrontier(rep *db.CoverageFrontierReport, env dataEnvelope) string
- coverageFrontierBlock · method · L94-L107 — func (t *ToolSet) coverageFrontierBlock(wrapup bool, env dataEnvelope) string
- renderCoverageFrontier · function · L109-L111 — func renderCoverageFrontier(rep *db.CoverageFrontierReport, wrapup bool, env dataEnvelope) string
- renderCoverageFrontierForDevice · function · L113-L183 — func renderCoverageFrontierForDevice(rep *db.CoverageFrontierReport, wrapup bool, env dataEnvelope, hasDevice bool) string
- renderCoverageEpoch · function · L187-L196 — func renderCoverageEpoch(rep *db.CoverageFrontierReport, hasDevice bool) string
- coverageFrontierBlocker · method · L201-L232 — func (t *ToolSet) coverageFrontierBlocker() (string, error)
- coverageFrontierOpen · method · L236-L242 — func (t *ToolSet) coverageFrontierOpen() (int, error)
- coverageFrontierCandidatesOmitted · method · L247-L253 — func (t *ToolSet) coverageFrontierCandidatesOmitted() (bool, error)
