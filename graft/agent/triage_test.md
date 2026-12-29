# agent/triage_test.go

- triageCandidate · function · L18-L21 — func triageCandidate() TriageCandidate
- triageExisting · function · L23-L28 — func triageExisting() []TriageCandidate
- newTriageServer · function · L32-L53 — func newTriageServer(t *testing.T, answers map[string]any, status int) (*httptest.Server, *map[string]any)
- TestSystemOneClient_DuplicateNamesExistingFinding · function · L55-L87 — func TestSystemOneClient_DuplicateNamesExistingFinding(t *testing.T)
- TestSystemOneClient_DistinctFinding · function · L89-L102 — func TestSystemOneClient_DistinctFinding(t *testing.T)
- TestSystemOneClient_UnknownChoiceIsNotADuplicate · function · L105-L118 — func TestSystemOneClient_UnknownChoiceIsNotADuplicate(t *testing.T)
- TestParseDuplicateAnswer_FallsBackToProbability · function · L121-L130 — func TestParseDuplicateAnswer_FallsBackToProbability(t *testing.T)
- TestSystemOneClient_ErrorOnBadStatus · function · L132-L138 — func TestSystemOneClient_ErrorOnBadStatus(t *testing.T)
- TestSystemOneClient_NoCallWithoutInput · function · L141-L161 — func TestSystemOneClient_NoCallWithoutInput(t *testing.T)
- TestTriageCandidates_SkipsNodesWithoutFindingRow · function · L166-L190 — func TestTriageCandidates_SkipsNodesWithoutFindingRow(t *testing.T)
- TestTriageCandidatesSkipsDismissedFindings · function · L195-L220 — func TestTriageCandidatesSkipsDismissedFindings(t *testing.T)
- TestTriageRelevant_PrefersRelevanceOverRecency · function · L224-L242 — func TestTriageRelevant_PrefersRelevanceOverRecency(t *testing.T)
- TestBuildDuplicateState_CapsPerEntry · function · L244-L261 — func TestBuildDuplicateState_CapsPerEntry(t *testing.T)
- TestBuildDuplicateState_Caps · function · L263-L275 — func TestBuildDuplicateState_Caps(t *testing.T)
- TestTriageDuplicateHit_Threshold · function · L277-L304 — func TestTriageDuplicateHit_Threshold(t *testing.T)
- TestTriageThresholdConcurrentSetAndRead · function · L308-L325 — func TestTriageThresholdConcurrentSetAndRead(t *testing.T)
- TestSetTriageMinConfidenceZeroRestoresDefault · function · L327-L341 — func TestSetTriageMinConfidenceZeroRestoresDefault(t *testing.T)
- TestTriageFirstLineRespectsUTF8RuneBoundary · function · L343-L351 — func TestTriageFirstLineRespectsUTF8RuneBoundary(t *testing.T)
