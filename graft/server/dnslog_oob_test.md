# server/dnslog_oob_test.go

- encryptedDNSLogStub · struct · L29-L36 — encryptedDNSLogStub
- newEncryptedDNSLogStub · function · L38-L118 — func newEncryptedDNSLogStub(t *testing.T) (*encryptedDNSLogStub, dnslogConfigValue)
- enqueue · method · L120-L125 — func (st *encryptedDNSLogStub) enqueue(corrID string, event map[string]any)
- TestDNSLogPollIntervalParsing · function · L127-L146 — func TestDNSLogPollIntervalParsing(t *testing.T)
- TestDNSLogBackgroundPollBuffersForManualPollAndDedupes · function · L148-L225 — func TestDNSLogBackgroundPollBuffersForManualPollAndDedupes(t *testing.T)
- TestDNSLogOOBWakesActiveTaskPlannerAndSkipsPausedTasks · function · L227-L312 — func TestDNSLogOOBWakesActiveTaskPlannerAndSkipsPausedTasks(t *testing.T)
- TestDNSLogOOBDedupeUsesFullIDAndStripsNULBytes · function · L314-L362 — func TestDNSLogOOBDedupeUsesFullIDAndStripsNULBytes(t *testing.T)
- TestDNSLogOOBRecordsFactAndWakesPlannerPG · function · L364-L478 — func TestDNSLogOOBRecordsFactAndWakesPlannerPG(t *testing.T)
- TestDNSLogOOBWakesPlannerLoopUnderQuietModePG · function · L483-L520 — func TestDNSLogOOBWakesPlannerLoopUnderQuietModePG(t *testing.T)
- TestDNSLogDrainTriggersIfNoOOBPreservesConcurrentOOB · function · L522-L580 — func TestDNSLogDrainTriggersIfNoOOBPreservesConcurrentOOB(t *testing.T)
- TestDNSLogOOBSkipsPausedAndDeletedTasksAfterPoll · function · L582-L747 — func TestDNSLogOOBSkipsPausedAndDeletedTasksAfterPoll(t *testing.T)
- TestDNSLogOOBMidPollPauseAndDeleteBlockPGWrites · function · L749-L821 — func TestDNSLogOOBMidPollPauseAndDeleteBlockPGWrites(t *testing.T)
- TestDNSLogFailedCreateClosesSessionForConcurrentPollWaiters · function · L823-L902 — func TestDNSLogFailedCreateClosesSessionForConcurrentPollWaiters(t *testing.T)
- TestDNSLogUTF8SafeTruncation · function · L904-L951 — func TestDNSLogUTF8SafeTruncation(t *testing.T)
- TestDNSLogOOBPauseAndDeleteAfterAdmissionBlockAllWritesPG · function · L953-L1103 — func TestDNSLogOOBPauseAndDeleteAfterAdmissionBlockAllWritesPG(t *testing.T)
- TestDNSLogOOBActivityRejectedByAuthoritativeProvenanceChecksPG · function · L1105-L1217 — func TestDNSLogOOBActivityRejectedByAuthoritativeProvenanceChecksPG(t *testing.T)
- TestDNSLogOOBOwnerAttributionMismatchRefusesAllWritesPG · function · L1219-L1347 — func TestDNSLogOOBOwnerAttributionMismatchRefusesAllWritesPG(t *testing.T)
