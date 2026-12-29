# server/task_llm_health_test.go

- healthHooks · function · L16-L26 — func healthHooks(reg *llmpool.Registry, p llm.Provider, healthID int64) taskLLMStreamHooks
- TestTaskLLMRecordsHealthOnSuccess · function · L29-L45 — func TestTaskLLMRecordsHealthOnSuccess(t *testing.T)
- TestTaskLLMRecordsNonFailoverErrorLikeThePool · function · L50-L67 — func TestTaskLLMRecordsNonFailoverErrorLikeThePool(t *testing.T)
- TestTaskLLMRecordsEveryStreamAttempt · function · L71-L84 — func TestTaskLLMRecordsEveryStreamAttempt(t *testing.T)
- TestTaskLLMRecordsCommittedFailureAsNoHealthEvent · function · L88-L99 — func TestTaskLLMRecordsCommittedFailureAsNoHealthEvent(t *testing.T)
- TestTaskLLMRecordsNoHealthWithoutProfile · function · L103-L111 — func TestTaskLLMRecordsNoHealthWithoutProfile(t *testing.T)
- TestHealthIDForSkipsPooledProviders · function · L115-L130 — func TestHealthIDForSkipsPooledProviders(t *testing.T)
- TestStreamHooksRecordBreakerHealth · function · L133-L150 — func TestStreamHooksRecordBreakerHealth(t *testing.T)
