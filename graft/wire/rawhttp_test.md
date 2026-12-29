# wire/rawhttp_test.go

- TestBuildRequestPreservesRawHeaders · function · L16-L45 — func TestBuildRequestPreservesRawHeaders(t *testing.T)
- TestDoRawHTTPPreservesWireBytesAndResponseHeaders · function · L47-L98 — func TestDoRawHTTPPreservesWireBytesAndResponseHeaders(t *testing.T)
- rawRaceServer · function · L102-L131 — func rawRaceServer(t *testing.T, n int) (string, <-chan []byte, func())
- TestRaceHTTPLastByteMixedPOSTAndGET · function · L133-L172 — func TestRaceHTTPLastByteMixedPOSTAndGET(t *testing.T)
- contains · function · L174-L181 — func contains(list []string, want string) bool
- TestRaceHTTPH2SinglePacket · function · L183-L235 — func TestRaceHTTPH2SinglePacket(t *testing.T)
- TestRaceH2RejectsHeterogeneousAuthority · function · L237-L249 — func TestRaceH2RejectsHeterogeneousAuthority(t *testing.T)
- TestRaceLastByteRejectsInvalidShape · function · L251-L268 — func TestRaceLastByteRejectsInvalidShape(t *testing.T)
- TestRaceLastByteCancellationClosesStalledConnections · function · L270-L311 — func TestRaceLastByteCancellationClosesStalledConnections(t *testing.T)
- TestChunkedProgressAtResumesIncompleteTrailer · function · L313-L328 — func TestChunkedProgressAtResumesIncompleteTrailer(t *testing.T)
- TestDoRawHTTPCompletesSplitChunkedTrailerOnKeepAlive · function · L330-L369 — func TestDoRawHTTPCompletesSplitChunkedTrailerOnKeepAlive(t *testing.T)
