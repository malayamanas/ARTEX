# traffic/wire_hints_test.go

- hintRunner · struct · L13-L18 — hintRunner
- newHintRunner · function · L20-L28 — func newHintRunner(t *testing.T) *hintRunner
- bash · method · L31-L40 — func (r *hintRunner) bash(command string, requests func()) string
- send · method · L42-L54 — func (r *hintRunner) send(method, path, body string, status int, page string, header ...string)
- lastID · method · L56-L63 — func (r *hintRunner) lastID() string
- TestHintWAF · function · L65-L113 — func TestHintWAF(t *testing.T)
- TestHintWAFKnowsWireExchanges · function · L116-L131 — func TestHintWAFKnowsWireExchanges(t *testing.T)
- TestHintWAFSparesOtherRefusals · function · L134-L171 — func TestHintWAFSparesOtherRefusals(t *testing.T)
- TestHintRace · function · L173-L250 — func TestHintRace(t *testing.T)
- TestHintRaceRoutes · function · L252-L262 — func TestHintRaceRoutes(t *testing.T)
- TestHintDesync · function · L264-L318 — func TestHintDesync(t *testing.T)
- TestHintTextsAreShortAndValid · function · L321-L333 — func TestHintTextsAreShortAndValid(t *testing.T)
- TestHintsWithoutAnIntent · function · L335-L348 — func TestHintsWithoutAnIntent(t *testing.T)
- TestHintOfAnEndedCallIsNotLost · function · L351-L359 — func TestHintOfAnEndedCallIsNotLost(t *testing.T)
- TestHintMemoryIsBounded · function · L361-L371 — func TestHintMemoryIsBounded(t *testing.T)
- TestSignalNextSteps · function · L373-L387 — func TestSignalNextSteps(t *testing.T)
