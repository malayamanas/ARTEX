# agent/debrief_test.go

- fakeDebriefRecorder · struct · L14-L19 — fakeDebriefRecorder
- Record · method · L21-L23 — func (f *fakeDebriefRecorder) Record(context.Context, db.RecordFindingInput, []db.TrafficRef) (*db.RecordedFinding, error)
- TrafficExistsForTask · method · L25-L34 — func (f *fakeDebriefRecorder) TrafficExistsForTask(_ context.Context, taskID int64, id string) (bool, error)
- TestParseDebriefSections · function · L36-L68 — func TestParseDebriefSections(t *testing.T)
- TestParseDebriefToleratesEmptyAndNoHTTP · function · L70-L99 — func TestParseDebriefToleratesEmptyAndNoHTTP(t *testing.T)
- TestVerifyDebriefTrafficFiltersMissingForeignAndNoHTTP · function · L101-L142 — func TestVerifyDebriefTrafficFiltersMissingForeignAndNoHTTP(t *testing.T)
- TestVerifyDebriefExcludesInvalidTokenWithoutStoringIt · function · L144-L159 — func TestVerifyDebriefExcludesInvalidTokenWithoutStoringIt(t *testing.T)
- TestDebriefRedactsSecrets · function · L161-L203 — func TestDebriefRedactsSecrets(t *testing.T)
- TestRenderTriggersUsesOneCombinedWorkerResultLookup · function · L205-L256 — func TestRenderTriggersUsesOneCombinedWorkerResultLookup(t *testing.T)
- TestAttachDebriefMetadataAndWorkerOutputMap · function · L258-L315 — func TestAttachDebriefMetadataAndWorkerOutputMap(t *testing.T)
- TestFrameWorkerDebriefStaysInDataEnvelope · function · L317-L350 — func TestFrameWorkerDebriefStaysInDataEnvelope(t *testing.T)
- TestWorkerAndPlannerPromptsCarryFalsificationAndDebrief · function · L352-L393 — func TestWorkerAndPlannerPromptsCarryFalsificationAndDebrief(t *testing.T)
- TestParseDebriefResetsSectionOnUnknownHeader · function · L395-L408 — func TestParseDebriefResetsSectionOnUnknownHeader(t *testing.T)
- TestVerifyDebriefCountsAllCitedIDsOfDroppedEntry · function · L410-L423 — func TestVerifyDebriefCountsAllCitedIDsOfDroppedEntry(t *testing.T)
- TestParseDebriefRejectsTruncatedCitationOverflow · function · L425-L443 — func TestParseDebriefRejectsTruncatedCitationOverflow(t *testing.T)
- TestParseDebriefAuditsOverbroadFalsifiedClaims · function · L445-L522 — func TestParseDebriefAuditsOverbroadFalsifiedClaims(t *testing.T)
- TestParseDebriefEvidenceLocusDoesNotMaskUnscopedClaim · function · L524-L554 — func TestParseDebriefEvidenceLocusDoesNotMaskUnscopedClaim(t *testing.T)
- mustJSON · function · L556-L559 — func mustJSON(v any) []byte
