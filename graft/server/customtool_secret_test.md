# server/customtool_secret_test.go

- TestFixedHTTPOrigin · function · L25-L50 — func TestFixedHTTPOrigin(t *testing.T)
- TestHTTPToolSecretOrigin · function · L52-L64 — func TestHTTPToolSecretOrigin(t *testing.T)
- TestUnmaskToolExecRequiresFixedOriginForSecrets · function · L66-L83 — func TestUnmaskToolExecRequiresFixedOriginForSecrets(t *testing.T)
- noSandbox · function · L85-L90 — func noSandbox(t *testing.T)
- TestHTTPToolRefusesParameterizedAuthorityWithSecrets · function · L92-L106 — func TestHTTPToolRefusesParameterizedAuthorityWithSecrets(t *testing.T)
- TestUnmaskToolExecRejectsMalformedHTTPExec · function · L108-L113 — func TestUnmaskToolExecRejectsMalformedHTTPExec(t *testing.T)
- TestUnmaskToolExecRefusesProxyChangeWithSecrets · function · L115-L145 — func TestUnmaskToolExecRefusesProxyChangeWithSecrets(t *testing.T)
- TestHTTPToolRefusesParameterizedAuthorityWithBodySecret · function · L147-L161 — func TestHTTPToolRefusesParameterizedAuthorityWithBodySecret(t *testing.T)
- TestHTTPToolSecretStaysOnConfiguredOrigin · function · L163-L204 — func TestHTTPToolSecretStaysOnConfiguredOrigin(t *testing.T)
- TestHTTPToolSecretAllowsSameOriginRedirect · function · L206-L234 — func TestHTTPToolSecretAllowsSameOriginRedirect(t *testing.T)
- TestUnmaskToolExecRejectsCaseFoldedKeys · function · L236-L282 — func TestUnmaskToolExecRejectsCaseFoldedKeys(t *testing.T)
- TestMaskToolExecHandlesCaseFoldedKeys · function · L284-L309 — func TestMaskToolExecHandlesCaseFoldedKeys(t *testing.T)
- TestMaskToolExecCanonicalizesAndRoundTripsLegacyKeys · function · L311-L381 — func TestMaskToolExecCanonicalizesAndRoundTripsLegacyKeys(t *testing.T)
- TestHTTPToolRedactionSelection · function · L383-L427 — func TestHTTPToolRedactionSelection(t *testing.T)
- startCustomToolRecordingProxy · function · L429-L464 — func startCustomToolRecordingProxy(t *testing.T, requireAuth bool) (*Server, *traffic.Traffic)
- TestCustomHTTPToolRecordingProxyRedactsSecrets · function · L472-L730 — func TestCustomHTTPToolRecordingProxyRedactsSecrets(t *testing.T)
- observedReq · struct · L479-L486 — observedReq
