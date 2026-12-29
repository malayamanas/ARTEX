# traffic/target_health_transport_test.go

- transportSample · function · L9-L14 — func transportSample(task, host, source, id string, at time.Time) TargetHealthSample
- TestTargetHealthTransportWarnsAfterHealthyBaseline · function · L16-L39 — func TestTargetHealthTransportWarnsAfterHealthyBaseline(t *testing.T)
- TestTargetHealthTransportIgnoresFailuresWithoutHealthyBaseline · function · L41-L66 — func TestTargetHealthTransportIgnoresFailuresWithoutHealthyBaseline(t *testing.T)
- TestTargetHealthTransportKeyedByTaskAndHostPort · function · L68-L95 — func TestTargetHealthTransportKeyedByTaskAndHostPort(t *testing.T)
- TestTargetHealthTransportNormalizesExplicitPorts · function · L97-L115 — func TestTargetHealthTransportNormalizesExplicitPorts(t *testing.T)
- TestTargetHealthTransportDeduplicatesSourcesAndResets · function · L117-L174 — func TestTargetHealthTransportDeduplicatesSourcesAndResets(t *testing.T)
- TestTargetHealthTransportPairsOneToOneAndKeepsIndependentSOCKS5 · function · L176-L195 — func TestTargetHealthTransportPairsOneToOneAndKeepsIndependentSOCKS5(t *testing.T)
- TestTargetHealthTransportEscalatesOnlyAfterFifteenSeconds · function · L197-L272 — func TestTargetHealthTransportEscalatesOnlyAfterFifteenSeconds(t *testing.T)
- TestTargetHealthTransportRejectsRecordsBeforeHealthyResponse · function · L274-L307 — func TestTargetHealthTransportRejectsRecordsBeforeHealthyResponse(t *testing.T)
- TestTargetHealthTransportWindowPrunesOldFailures · function · L309-L321 — func TestTargetHealthTransportWindowPrunesOldFailures(t *testing.T)
- TestTargetHealthTransportTrimsTrailingDNSDots · function · L323-L339 — func TestTargetHealthTransportTrimsTrailingDNSDots(t *testing.T)
- TestTargetHealthTransportEscalationAnchorsWindowAtNewestEvent · function · L341-L365 — func TestTargetHealthTransportEscalationAnchorsWindowAtNewestEvent(t *testing.T)
- TestTargetHealthTransportDelayedOldFailureCannotCompleteNewBurst · function · L367-L384 — func TestTargetHealthTransportDelayedOldFailureCannotCompleteNewBurst(t *testing.T)
- TestTargetHealthTransportWarningTimeUsesNewestFailure · function · L386-L423 — func TestTargetHealthTransportWarningTimeUsesNewestFailure(t *testing.T)
- TestTargetHealthOutageCurrentKeepsBareApplicationHost · function · L425-L446 — func TestTargetHealthOutageCurrentKeepsBareApplicationHost(t *testing.T)
- TestTargetHealthTransportRecoverAndOtherHealthy · function · L448-L474 — func TestTargetHealthTransportRecoverAndOtherHealthy(t *testing.T)
