# agent/fact_provenance_echo_test.go

- echoTestIntent · struct · L14-L20 — echoTestIntent
- newEchoTestIntent · function · L22-L28 — func newEchoTestIntent(t *testing.T) *echoTestIntent
- call · method · L32-L45 — func (e *echoTestIntent) call(tool string, input map[string]string, output string) int64
- fact · method · L49-L68 — func (e *echoTestIntent) fact(evidence string) (payload map[string]any, proved bool, refusal string)
- TestFactProvenanceRefusesEchoedToolInput · function · L73-L112 — func TestFactProvenanceRefusesEchoedToolInput(t *testing.T)
- TestFactProvenanceAcceptsToolOutputNotInInput · function · L117-L132 — func TestFactProvenanceAcceptsToolOutputNotInInput(t *testing.T)
