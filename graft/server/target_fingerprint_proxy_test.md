# server/target_fingerprint_proxy_test.go

- TestFingerprintTransportUsesConfiguredProxy · function · L20-L57 — func TestFingerprintTransportUsesConfiguredProxy(t *testing.T)
- TestFingerprintTransportReturnsPinnedUpstreamDialError · function · L59-L95 — func TestFingerprintTransportReturnsPinnedUpstreamDialError(t *testing.T)
- TestFingerprintTransportReturnsTLSVerificationErrorRegardlessOfStatus · function · L97-L127 — func TestFingerprintTransportReturnsTLSVerificationErrorRegardlessOfStatus(t *testing.T)
- TestFingerprintUpstreamErrorKeepsPinnedDialFailure · function · L129-L138 — func TestFingerprintUpstreamErrorKeepsPinnedDialFailure(t *testing.T)
- TestFingerprintTransportKeepsOriginBadGatewayResponse · function · L140-L164 — func TestFingerprintTransportKeepsOriginBadGatewayResponse(t *testing.T)
- TestFingerprintDoesNotUseRecorderWithMismatchedUpstream · function · L166-L181 — func TestFingerprintDoesNotUseRecorderWithMismatchedUpstream(t *testing.T)
- TestFingerprintTransportReturnsRecorderOriginFailure · function · L183-L232 — func TestFingerprintTransportReturnsRecorderOriginFailure(t *testing.T)
- TestFingerprintGlobalProxyOpensSandboxPinnedAddress · function · L234-L271 — func TestFingerprintGlobalProxyOpensSandboxPinnedAddress(t *testing.T)
- assertFingerprintProxy · function · L273-L286 — func assertFingerprintProxy(t *testing.T, tr *fingerprintProxyTransport, want string)
