# traffic/transparent_test.go

- makeSockaddrInBytes · function · L23-L29 — func makeSockaddrInBytes(family uint16, port uint16, ip [4]byte) []byte
- TestParseOriginalDstIPv4 · function · L31-L89 — func TestParseOriginalDstIPv4(t *testing.T)
- TestIsSelfRedirect · function · L91-L115 — func TestIsSelfRedirect(t *testing.T)
- TestTransparentTCPFlagOffAndIPv6BindRejected · function · L117-L153 — func TestTransparentTCPFlagOffAndIPv6BindRejected(t *testing.T)
- TestTransparentTCPRelayHalfCloseAndStoreRow · function · L155-L240 — func TestTransparentTCPRelayHalfCloseAndStoreRow(t *testing.T)
- TestTransparentTCPMalformedOrigDstAndSelfLoopRefusedBeforeDial · function · L242-L345 — func TestTransparentTCPMalformedOrigDstAndSelfLoopRefusedBeforeDial(t *testing.T)
- TestTransparentTCPDeniedTargetAndGovernorRefusedBeforeDial · function · L347-L461 — func TestTransparentTCPDeniedTargetAndGovernorRefusedBeforeDial(t *testing.T)
- TestTransparentTCPByteCapsTruncationBlobSpillAndConcurrency · function · L463-L579 — func TestTransparentTCPByteCapsTruncationBlobSpillAndConcurrency(t *testing.T)
