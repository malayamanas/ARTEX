# server/falsification_debrief_test.go

- fakePromptReseedStore · struct · L12-L23 — fakePromptReseedStore
- GetSetting · method · L25-L28 — func (f *fakePromptReseedStore) GetSetting(key string) (string, bool, error)
- SetSetting · method · L30-L37 — func (f *fakePromptReseedStore) SetSetting(key, value string) error
- GetAgentByKey · method · L39-L41 — func (f *fakePromptReseedStore) GetAgentByKey(string) (*db.Agent, error)
- CurrentPrompt · method · L43-L45 — func (f *fakePromptReseedStore) CurrentPrompt(int64) (string, error)
- ResetPromptToDefault · method · L47-L56 — func (f *fakePromptReseedStore) ResetPromptToDefault(agentID int64, tmpl string) (int, error)
- TestReseedPromptDefaultRefreshesChangedPromptsOnce · function · L58-L97 — func TestReseedPromptDefaultRefreshesChangedPromptsOnce(t *testing.T)
- TestReseedPromptDefaultSkipsFreshEqualOrMissingAndSetsFlag · function · L99-L132 — func TestReseedPromptDefaultSkipsFreshEqualOrMissingAndSetsFlag(t *testing.T)
