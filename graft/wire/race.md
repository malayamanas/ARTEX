# wire/race.go

- RaceHTTPRequest · struct · L42-L53 — RaceHTTPRequest
- applyRaceBodyBudget · function · L61-L89 — func applyRaceBodyBudget(attempts []RawHTTPResult, total *int64, limit int64)
- combinedSendChecks · function · L91-L112 — func combinedSendChecks(batch func() error, requests []RawHTTPRequest) func() error
- RaceHTTPResult · struct · L115-L129 — RaceHTTPResult
- ExpandRaceRequests · function · L133-L135 — func ExpandRaceRequests(req RaceHTTPRequest) ([]RawHTTPRequest, error)
- expandRaceRequests · function · L137-L162 — func expandRaceRequests(req RaceHTTPRequest) ([]RawHTTPRequest, error)
- RaceHTTP · function · L169-L298 — func RaceHTTP(ctx context.Context, req RaceHTTPRequest, dial DialContext) (RaceHTTPResult, error)
- h1Prepared · struct · L300-L311 — h1Prepared
- h1SetupFailure · function · L313-L336 — func h1SetupFailure(requests []RawHTTPRequest, prepared []h1Prepared, failedAt int, duringWrite, transport bool, msg string) RaceHTTPResult
- raceLastByteH1 · function · L338-L458 — func raceLastByteH1(ctx context.Context, requests []RawHTTPRequest, dial DialContext, sendCheck func() error, maxBodyBytes int) (RaceHTTPResult, error)
- sameWireTLS · function · L460-L473 — func sameWireTLS(a, b RawHTTPRequest, aHost, bHost string) bool
- h2Req · struct · L475-L483 — h2Req
- raceH2SinglePacket · function · L485-L919 — func raceH2SinglePacket(ctx context.Context, requests []RawHTTPRequest, dial DialContext, sendCheck func() error, maxBodyPerRace int64) (RaceHTTPResult, error)
- streamState · struct · L712-L724 — streamState
- buildRaceSummary · function · L921-L951 — func buildRaceSummary(mode string, attempts []RawHTTPResult) RaceHTTPResult
