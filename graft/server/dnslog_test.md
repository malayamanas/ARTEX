# server/dnslog_test.go

- TestDNSLogSettingsAndTools · function · L20-L155 — func TestDNSLogSettingsAndTools(t *testing.T)
- TestDNSLogToolBinding · function · L157-L194 — func TestDNSLogToolBinding(t *testing.T)
- dnslogCleanupTransport · type · L196-L196 — dnslogCleanupTransport func(*http.Request) (*http.Response, error)
- RoundTrip · method · L198-L198 — func (f dnslogCleanupTransport) RoundTrip(r *http.Request) (*http.Response, error)
- dnslogCancelBody · struct · L200-L203 — dnslogCancelBody
- Close · method · L205-L205 — func (b dnslogCancelBody) Close() error
- TestDNSLogConnectionTestReleasesQuota · function · L207-L291 — func TestDNSLogConnectionTestReleasesQuota(t *testing.T)
- TestDNSLogResetAndTargetGate · function · L293-L310 — func TestDNSLogResetAndTargetGate(t *testing.T)
- dnslogSettingsTestServer · function · L312-L334 — func dnslogSettingsTestServer(t *testing.T) (*Server, func(dnslogConfigValue) *httptest.ResponseRecorder)
- TestDNSLogConfigurationChangeReleasesQuotas · function · L336-L381 — func TestDNSLogConfigurationChangeReleasesQuotas(t *testing.T)
- TestDNSLogConfigurationChangeDuringRegistration · function · L383-L427 — func TestDNSLogConfigurationChangeDuringRegistration(t *testing.T)
- result · struct · L397-L400 — result
- TestDNSLogFailedOrUnchangedSavePreservesAllocations · function · L429-L477 — func TestDNSLogFailedOrUnchangedSavePreservesAllocations(t *testing.T)
