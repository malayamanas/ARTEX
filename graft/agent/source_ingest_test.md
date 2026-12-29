# agent/source_ingest_test.go

- fakeFrontierKey · struct · L20-L22 — fakeFrontierKey
- fakeSourceIngestBackend · struct · L24-L33 — fakeSourceIngestBackend
- newFakeSourceIngestBackend · function · L35-L47 — func newFakeSourceIngestBackend(inScope ...string) *fakeSourceIngestBackend
- HostInDeclaredScope · method · L49-L53 — func (f *fakeSourceIngestBackend) HostInDeclaredScope(_ int64, host string) (bool, error)
- TaskCoverageConfig · method · L55-L59 — func (f *fakeSourceIngestBackend) TaskCoverageConfig(_ int64) (string, string, []string, error)
- CoverageFrontierFull · method · L61-L69 — func (f *fakeSourceIngestBackend) CoverageFrontierFull(_ int64) (bool, error)
- IngestSourceSurfaceCells · method · L71-L97 — func (f *fakeSourceIngestBackend) IngestSourceSurfaceCells(_ int64, targetHost string, cells []db.SourceFrontierCell, _ string, candidatesOmitted bool) (int, int, bool, bool, error)
- ListFactNodes · method · L99-L105 — func (f *fakeSourceIngestBackend) ListFactNodes() ([]*db.Node, error)
- RecordFacts · method · L107-L137 — func (f *fakeSourceIngestBackend) RecordFacts(facts []factItem) (int, int, []string, error)
- TestNormalizeSourceTarget · function · L139-L167 — func TestNormalizeSourceTarget(t *testing.T)
- TestSourceSurfaceCellsMappingAndCap · function · L169-L253 — func TestSourceSurfaceCellsMappingAndCap(t *testing.T)
- TestSourceHashesForFactCappedRules · function · L255-L272 — func TestSourceHashesForFactCappedRules(t *testing.T)
- TestIngestSourceSurfaceScopeEnforcement · function · L274-L300 — func TestIngestSourceSurfaceScopeEnforcement(t *testing.T)
- TestIngestSourceSurfaceIdempotentSecretRedactionAndPreserveCompleted · function · L302-L383 — func TestIngestSourceSurfaceIdempotentSecretRedactionAndPreserveCompleted(t *testing.T)
- TestIngestSourceSurfaceCappedZeroAddedPreservesFactIdentityAndRetries · function · L385-L482 — func TestIngestSourceSurfaceCappedZeroAddedPreservesFactIdentityAndRetries(t *testing.T)
- TestIngestSourceSurfaceExactFillAndBaseURLDistinction · function · L484-L557 — func TestIngestSourceSurfaceExactFillAndBaseURLDistinction(t *testing.T)
- TestIngestSourceSurfaceInputsPathSourceDirAndGoalMode · function · L559-L649 — func TestIngestSourceSurfaceInputsPathSourceDirAndGoalMode(t *testing.T)
- TestIngestSourceSurfaceToolRegistration · function · L651-L672 — func TestIngestSourceSurfaceToolRegistration(t *testing.T)
