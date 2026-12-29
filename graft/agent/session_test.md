# agent/session_test.go

- sessionProbe · struct · L21-L25 — sessionProbe
- Stream · method · L27-L37 — func (p *sessionProbe) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L39-L48 — func (p *sessionProbe) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- seen · method · L50-L54 — func (p *sessionProbe) seen() []string
- jsonlFiles · function · L57-L73 — func jsonlFiles(t *testing.T, dir string) []string
- damageTranscript · function · L77-L94 — func damageTranscript(t *testing.T, store *transcript.Store, id string, unreadable bool) string
- assertTranscriptUntouched · function · L98-L112 — func assertTranscriptUntouched(t *testing.T, store *transcript.Store, id, original string, unreadable bool)
- assertRestoreError · function · L114-L119 — func assertRestoreError(t *testing.T, err error, calls int)
- TestChatSessionIdentityWithoutTranscript · function · L126-L141 — func TestChatSessionIdentityWithoutTranscript(t *testing.T)
- TestChatMissingTranscriptStartsFresh · function · L143-L157 — func TestChatMissingTranscriptStartsFresh(t *testing.T)
- TestChatRefusesDamagedTranscript · function · L159-L171 — func TestChatRefusesDamagedTranscript(t *testing.T)
- TestChatResumesSignedThinkingHistory · function · L173-L205 — func TestChatResumesSignedThinkingHistory(t *testing.T)
- sessionFixture · struct · L208-L213 — sessionFixture
- newSessionFixture · function · L215-L232 — func newSessionFixture(t *testing.T) sessionFixture
- run · method · L235-L254 — func (f sessionFixture) run(t *testing.T, kind string, p *sessionProbe, tx *transcript.Store) (string, error)
- TestAgentSessionIdentityWithAndWithoutTranscript · function · L256-L285 — func TestAgentSessionIdentityWithAndWithoutTranscript(t *testing.T)
- TestAgentRefusesDamagedTranscript · function · L287-L305 — func TestAgentRefusesDamagedTranscript(t *testing.T)
