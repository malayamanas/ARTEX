# server/side_questions_test.go

- TestSideModelTimeoutIdentity · function · L24-L34 — func TestSideModelTimeoutIdentity(t *testing.T)
- sideHTTPProvider · struct · L36-L40 — sideHTTPProvider
- Stream · method · L42-L58 — func (p *sideHTTPProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- Complete · method · L59-L70 — func (p *sideHTTPProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- TestSideHTTPPreparationCancellationAndClear · function · L72-L143 — func TestSideHTTPPreparationCancellationAndClear(t *testing.T)
- sideHTTPFixture · struct · L145-L151 — sideHTTPFixture
- newSideHTTPFixture · function · L153-L184 — func newSideHTTPFixture(t *testing.T) *sideHTTPFixture
- call · method · L185-L196 — func (f *sideHTTPFixture) call(t *testing.T, method, path string, body any, want int) *httptest.ResponseRecorder
- conversation · method · L197-L205 — func (f *sideHTTPFixture) conversation(t *testing.T) (sidequestion.Parent, string)
- checkpoint · method · L206-L213 — func (f *sideHTTPFixture) checkpoint(t *testing.T, p sidequestion.Parent) sidequestion.Snapshot
- decodeSide · function · L214-L221 — func decodeSide(t *testing.T, w *httptest.ResponseRecorder) sidequestion.Exchange
- waitSide · function · L222-L237 — func waitSide(t *testing.T, d *db.DB, id, status string) *sidequestion.Exchange
- TestSideHTTPBusyIsolationClearAndReconnect · function · L239-L316 — func TestSideHTTPBusyIsolationClearAndReconnect(t *testing.T)
- TestSideHTTPGlobalLimitTaskWorkerAndDeletion · function · L318-L365 — func TestSideHTTPGlobalLimitTaskWorkerAndDeletion(t *testing.T)
- TestSideCheckpointPersistsBeforeAdmissionAndRestart · function · L367-L426 — func TestSideCheckpointPersistsBeforeAdmissionAndRestart(t *testing.T)
- TestSideRejectsDeletedOrChangedCachedProfile · function · L428-L457 — func TestSideRejectsDeletedOrChangedCachedProfile(t *testing.T)
- TestSideTaskDrainPersistsBeforeArchive · function · L459-L502 — func TestSideTaskDrainPersistsBeforeArchive(t *testing.T)
- TestSideRestoredWorkerRuntimePublishesNewCheckpoint · function · L504-L546 — func TestSideRestoredWorkerRuntimePublishesNewCheckpoint(t *testing.T)
