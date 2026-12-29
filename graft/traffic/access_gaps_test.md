# traffic/access_gaps_test.go

- accessGaps · function · L10-L23 — func accessGaps(t *testing.T, tr *Traffic, host string) map[string]PassiveSignal
- TestTrafficSignalsAccessGaps · function · L25-L103 — func TestTrafficSignalsAccessGaps(t *testing.T)
- TestTrafficSignalsAccessGapsAreBounded · function · L105-L119 — func TestTrafficSignalsAccessGapsAreBounded(t *testing.T)
- accessHeaders · function · L124-L130 — func accessHeaders(kv ...string) map[string]string
- recordAccessExchanges · function · L132-L139 — func recordAccessExchanges(t *testing.T, tr *Traffic, exchanges ...ExternalExchange)
- assertNoAccessSecret · function · L141-L150 — func assertNoAccessSecret(t *testing.T, got map[string]PassiveSignal, secrets ...string)
- TestTrafficSignalsAccessGapsFollowACookieSession · function · L154-L179 — func TestTrafficSignalsAccessGapsFollowACookieSession(t *testing.T)
- TestTrafficSignalsAccessGapsFollowALoginOverTheSameCookie · function · L183-L210 — func TestTrafficSignalsAccessGapsFollowALoginOverTheSameCookie(t *testing.T)
- TestTrafficSignalsAccessGapsNeedAnAcceptedLogin · function · L213-L233 — func TestTrafficSignalsAccessGapsNeedAnAcceptedLogin(t *testing.T)
- TestTrafficSignalsAccessGapsNameTheLoginBehindAToken · function · L236-L281 — func TestTrafficSignalsAccessGapsNameTheLoginBehindAToken(t *testing.T)
- TestTrafficSignalsAccessGapsReadAJWTCookieAsAToken · function · L285-L308 — func TestTrafficSignalsAccessGapsReadAJWTCookieAsAToken(t *testing.T)
- TestTrafficSignalsAccessGapsKeepTheSessionThatCreatesAUser · function · L313-L343 — func TestTrafficSignalsAccessGapsKeepTheSessionThatCreatesAUser(t *testing.T)
- TestTrafficSignalsAccessGapsAPIKeyWithBearerToken · function · L347-L376 — func TestTrafficSignalsAccessGapsAPIKeyWithBearerToken(t *testing.T)
- TestTrafficSignalsAccessGapsDigestAuthStability · function · L380-L400 — func TestTrafficSignalsAccessGapsDigestAuthStability(t *testing.T)
- TestTrafficSignalsAccessGapsIgnoreClearedSetCookie · function · L404-L443 — func TestTrafficSignalsAccessGapsIgnoreClearedSetCookie(t *testing.T)
- TestTrafficSignalsAccessGapsInvalidateExpiredRepeatedCookie · function · L449-L497 — func TestTrafficSignalsAccessGapsInvalidateExpiredRepeatedCookie(t *testing.T)
