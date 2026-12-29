# agent/dead_ends_test.go

- named · method · L18-L26 — func (f *checkpointFixture) named(state, summary string) int64
- falsified · method · L29-L35 — func (f *checkpointFixture) falsified(intent int64, claims ...DebriefClaim)
- stopped · method · L38-L44 — func (f *checkpointFixture) stopped(intent int64, reason string)
- finding · method · L46-L55 — func (f *checkpointFixture) finding(intent int64, status string)
- deadEnds · method · L58-L66 — func (f *checkpointFixture) deadEnds() []string
- deadEndRows · function · L70-L77 — func deadEndRows(t *testing.T, block, nonce string) []string
- TestDeadEndsNoneGivesNoBlock · function · L79-L95 — func TestDeadEndsNoneGivesNoBlock(t *testing.T)
- TestDeadEndsBoundedNewestFirst · function · L97-L129 — func TestDeadEndsBoundedNewestFirst(t *testing.T)
- TestDeadEndsBlockerSources · function · L131-L160 — func TestDeadEndsBlockerSources(t *testing.T)
- TestDeadEndsWorkerCheckpoint · function · L164-L171 — func TestDeadEndsWorkerCheckpoint(t *testing.T)
- TestDeadEndsLeaveOutVerifiedGain · function · L173-L215 — func TestDeadEndsLeaveOutVerifiedGain(t *testing.T)
- TestDeadEndsBlockedNeedsARecordedBlocker · function · L219-L239 — func TestDeadEndsBlockedNeedsARecordedBlocker(t *testing.T)
- TestDeadEndsFrameAndRedactAgentText · function · L241-L258 — func TestDeadEndsFrameAndRedactAgentText(t *testing.T)
- promptOf · method · L264-L300 — func (f *checkpointFixture) promptOf(ctx context.Context, intent int64) (user, system string)
- TestDeadEndsReachPlannerAndWorker · function · L302-L349 — func TestDeadEndsReachPlannerAndWorker(t *testing.T)
- TestDeadEndsReadTheStoredDebriefShape · function · L352-L371 — func TestDeadEndsReadTheStoredDebriefShape(t *testing.T)
