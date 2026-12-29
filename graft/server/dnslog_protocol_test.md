# server/dnslog_protocol_test.go

- dnslogFixture · struct · L28-L35 — dnslogFixture
- dnslogTestProvider · function · L37-L128 — func dnslogTestProvider(t *testing.T) (*dnslogFixture, dnslogConfigValue)
- TestDNSLogProtocolRegisterPollClosePrivateProvider · function · L130-L165 — func TestDNSLogProtocolRegisterPollClosePrivateProvider(t *testing.T)
- TestDNSLogProtocolConfigValidation · function · L167-L192 — func TestDNSLogProtocolConfigValidation(t *testing.T)
- TestDNSLogProtocolIsolationAndConfigurationChangesDoNotSend · function · L194-L235 — func TestDNSLogProtocolIsolationAndConfigurationChangesDoNotSend(t *testing.T)
- TestDNSLogProtocolErrorsNeverFallbackOrExposeCredentials · function · L237-L268 — func TestDNSLogProtocolErrorsNeverFallbackOrExposeCredentials(t *testing.T)
- TestDNSLogProtocolCancellationTLSAndBoundedAllocations · function · L270-L296 — func TestDNSLogProtocolCancellationTLSAndBoundedAllocations(t *testing.T)
- TestDNSLogProtocolParallelAllocations · function · L298-L317 — func TestDNSLogProtocolParallelAllocations(t *testing.T)
- TestDNSLogProtocolMalformedPollResponses · function · L319-L340 — func TestDNSLogProtocolMalformedPollResponses(t *testing.T)
- TestDNSLogDialGuardMatrixAndRebinding · function · L342-L407 — func TestDNSLogDialGuardMatrixAndRebinding(t *testing.T)
- TestDNSLogOwnerQuotaAndBoundedOutput · function · L409-L437 — func TestDNSLogOwnerQuotaAndBoundedOutput(t *testing.T)
- TestDNSLogQueuedRequestsHonorCancellation · function · L439-L483 — func TestDNSLogQueuedRequestsHonorCancellation(t *testing.T)
