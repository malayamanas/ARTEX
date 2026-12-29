# traffic/stream_evidence_test.go

- sseStream · function · L23-L27 — func sseStream(t *testing.T, host string, events ...*mproxy.SSEEvent) (*Traffic, string)
- addSSE · function · L29-L49 — func addSSE(t *testing.T, tr *Traffic, host string, events ...*mproxy.SSEEvent) string
- transcript · function · L51-L58 — func transcript(t *testing.T, tr *Traffic, id string) (c2s, s2c string, ok bool)
- TestStreamTranscriptKeepsTheSidesApart · function · L60-L81 — func TestStreamTranscriptKeepsTheSidesApart(t *testing.T)
- TestToolPreviewOfBinaryMessages · function · L85-L97 — func TestToolPreviewOfBinaryMessages(t *testing.T)
- TestStreamTranscriptOfEvents · function · L99-L109 — func TestStreamTranscriptOfEvents(t *testing.T)
- TestStreamTranscriptWithoutMessages · function · L111-L116 — func TestStreamTranscriptWithoutMessages(t *testing.T)
- TestStreamTranscriptKeepsTheNewestMessages · function · L120-L144 — func TestStreamTranscriptKeepsTheNewestMessages(t *testing.T)
- TestStreamTranscriptUsesTheWholeLimit · function · L146-L157 — func TestStreamTranscriptUsesTheWholeLimit(t *testing.T)
- TestStreamTranscriptOfACutMessageStaysText · function · L161-L172 — func TestStreamTranscriptOfACutMessageStaysText(t *testing.T)
- TestStreamTranscriptRefusesALostOrDamagedMessage · function · L175-L196 — func TestStreamTranscriptRefusesALostOrDamagedMessage(t *testing.T)
- TestStreamTranscriptInsideReadEvidence · function · L200-L219 — func TestStreamTranscriptInsideReadEvidence(t *testing.T)
- TestStreamTranscriptBinaryFits · function · L221-L228 — func TestStreamTranscriptBinaryFits(t *testing.T)
- TestStreamTranscriptOfTruncatedMessages · function · L233-L263 — func TestStreamTranscriptOfTruncatedMessages(t *testing.T)
