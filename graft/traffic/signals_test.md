# traffic/signals_test.go

- makeTestJWT · function · L19-L24 — func makeTestJWT(header, payload map[string]any, sig string) string
- gzipBytes · function · L26-L37 — func gzipBytes(t *testing.T, s string) string
- TestTrafficSignalsDetectorsAndRedaction · function · L39-L364 — func TestTrafficSignalsDetectorsAndRedaction(t *testing.T)
- TestTrafficSignalsDeterminismWithManyParams · function · L366-L408 — func TestTrafficSignalsDeterminismWithManyParams(t *testing.T)
- TestTrafficSignalsPrefilterSpeedAndCache · function · L410-L445 — func TestTrafficSignalsPrefilterSpeedAndCache(t *testing.T)
- TestTrafficSignalsToolContract · function · L447-L466 — func TestTrafficSignalsToolContract(t *testing.T)
- TestTrafficSignalsAlgNoneNeedsARefusingRoute · function · L470-L509 — func TestTrafficSignalsAlgNoneNeedsARefusingRoute(t *testing.T)
- TestTrafficSignalsCORSDefaultPortSameOrigin · function · L511-L569 — func TestTrafficSignalsCORSDefaultPortSameOrigin(t *testing.T)
- TestTrafficSignalsWeakJWTRedirectAndPublicRouteGating · function · L571-L665 — func TestTrafficSignalsWeakJWTRedirectAndPublicRouteGating(t *testing.T)
- TestTrafficSignalsDeleteHostClearsCache · function · L667-L697 — func TestTrafficSignalsDeleteHostClearsCache(t *testing.T)
- TestTrafficSignalsNoSecretLeakInErrorsSourceMapsAndPaths · function · L699-L933 — func TestTrafficSignalsNoSecretLeakInErrorsSourceMapsAndPaths(t *testing.T)
- TestTrafficSignalsDeleteHostConcurrentOverlapNoReintroduction · function · L935-L1014 — func TestTrafficSignalsDeleteHostConcurrentOverlapNoReintroduction(t *testing.T)
- TestTrafficSignalsPathSanitizationPreservesReadableRoutesAndMasksSecrets · function · L1016-L1059 — func TestTrafficSignalsPathSanitizationPreservesReadableRoutesAndMasksSecrets(t *testing.T)
- TestTrafficSignalsMasksUpperSnakeSecretPathEndToEnd · function · L1061-L1121 — func TestTrafficSignalsMasksUpperSnakeSecretPathEndToEnd(t *testing.T)
- TestRedactSignalTextColonSeparatedSecrets · function · L1125-L1149 — func TestRedactSignalTextColonSeparatedSecrets(t *testing.T)
- TestRedactSignalTextFieldBoundaries · function · L1154-L1212 — func TestRedactSignalTextFieldBoundaries(t *testing.T)
