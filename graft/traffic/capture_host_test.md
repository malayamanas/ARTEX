# traffic/capture_host_test.go

- chainedWorker · function · L31-L38 — func chainedWorker(t *testing.T, tr *Traffic, recorder string) (send func(target, host string) (int, string))
- chainedEgress · function · L42-L78 — func chainedEgress(t *testing.T, tr *Traffic, recorder, upstream string) string
- ask · function · L81-L97 — func ask(t *testing.T, addr, request string) (int, string)
- TestUpstreamProxyFailureIsNotATransportFailureOfTheTarget · function · L102-L185 — func TestUpstreamProxyFailureIsNotATransportFailureOfTheTarget(t *testing.T)
- hostOrigin · function · L187-L207 — func hostOrigin(t *testing.T) (origin *httptest.Server, got func() string)
- TestCaptureChainKeepsTheHostHeader · function · L211-L268 — func TestCaptureChainKeepsTheHostHeader(t *testing.T)
- TestCredentialRulesAndTheHostOverride · function · L272-L315 — func TestCredentialRulesAndTheHostOverride(t *testing.T)
- TestMarkerHost · function · L317-L378 — func TestMarkerHost(t *testing.T)
