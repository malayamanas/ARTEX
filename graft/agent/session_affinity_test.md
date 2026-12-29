# agent/session_affinity_test.go

- affinityRT · type · L23-L23 — affinityRT func(*http.Request) (*http.Response, error)
- RoundTrip · method · L25-L25 — func (f affinityRT) RoundTrip(r *http.Request) (*http.Response, error)
- affinityResponse · function · L26-L28 — func affinityResponse(status int, body string) *http.Response
- affinityRequest · function · L29-L34 — func affinityRequest(sid string) *http.Request
- TestAffinityRecoveryPersistsAndPreservesInput · function · L35-L77 — func TestAffinityRecoveryPersistsAndPreservesInput(t *testing.T)
- TestAffinityNonMatchingErrorsAndBound · function · L78-L122 — func TestAffinityNonMatchingErrorsAndBound(t *testing.T)
- TestAffinityRecoveryRequiresEligibleRequest · function · L124-L168 — func TestAffinityRecoveryRequiresEligibleRequest(t *testing.T)
- TestAffinityBudgetSurvivesSDKRetry · function · L169-L207 — func TestAffinityBudgetSurvivesSDKRetry(t *testing.T)
- TestAffinityConcurrentRotationAndCapacity · function · L208-L241 — func TestAffinityConcurrentRotationAndCapacity(t *testing.T)
- TestAffinityCacheKeyIsRequestScoped · function · L242-L301 — func TestAffinityCacheKeyIsRequestScoped(t *testing.T)
- TestAffinityBodyPreservesFieldsAndReplay · function · L303-L345 — func TestAffinityBodyPreservesFieldsAndReplay(t *testing.T)
- TestAffinityPreservesRedirectPolicy · function · L347-L367 — func TestAffinityPreservesRedirectPolicy(t *testing.T)
- TestAffinityPreservesLegacyConfigAndOutputCap · function · L369-L455 — func TestAffinityPreservesLegacyConfigAndOutputCap(t *testing.T)
- TestAffinityResponsesPreservesOutputCap · function · L457-L503 — func TestAffinityResponsesPreservesOutputCap(t *testing.T)
- TestAffinityEndpointDefaultsMatchSDK · function · L505-L551 — func TestAffinityEndpointDefaultsMatchSDK(t *testing.T)
- TestAffinityOllamaWhitespaceDefault · function · L553-L580 — func TestAffinityOllamaWhitespaceDefault(t *testing.T)
