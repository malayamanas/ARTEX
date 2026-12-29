# agent/provider_quota_test.go

- roundTripperFunc · type · L15-L15 — roundTripperFunc func(*http.Request) (*http.Response, error)
- RoundTrip · method · L17-L17 — func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error)
- TestIsQuotaExhaustedMessage · function · L19-L57 — func TestIsQuotaExhaustedMessage(t *testing.T)
- TestQuotaAwareTransportOnlyNormalizesExplicitQuota429 · function · L59-L102 — func TestQuotaAwareTransportOnlyNormalizesExplicitQuota429(t *testing.T)
- TestProviderDoesNotRetryExplicitQuota429 · function · L104-L133 — func TestProviderDoesNotRetryExplicitQuota429(t *testing.T)
