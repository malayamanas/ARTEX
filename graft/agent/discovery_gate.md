# agent/discovery_gate.go

- DiscoveryWordlistRun · struct · L19-L23 — DiscoveryWordlistRun
- DiscoveryArtifact · struct · L27-L33 — DiscoveryArtifact
- MissingChecks · method · L35-L53 — func (a DiscoveryArtifact) MissingChecks() []string
- nonEmptyTrimmed · function · L55-L63 — func nonEmptyTrimmed(items []string) []string
- CompactSummary · method · L65-L74 — func (a DiscoveryArtifact) CompactSummary() string
- isRouteExhaustionClaim · function · L81-L83 — func isRouteExhaustionClaim(text string) bool
- isRouteDiscoveryRiskArea · function · L85-L93 — func isRouteDiscoveryRiskArea(riskArea string) bool
- normalizeDiscoverySurfaceHost · function · L95-L117 — func normalizeDiscoverySurfaceHost(surface string) string
- isLikelyNonHostFilename · function · L119-L130 — func isLikelyNonHostFilename(tok string) bool
- extractDiscoveryClaimHosts · function · L132-L157 — func extractDiscoveryClaimHosts(text string) []string
- storedDiscoveryCoverage · struct · L159-L163 — storedDiscoveryCoverage
- decodeDiscoveryCoverageNode · function · L165-L187 — func decodeDiscoveryCoverageNode(n *db.Node) (storedDiscoveryCoverage, bool)
- hasCompleteDiscoveryCoverageForClaim · function · L189-L234 — func hasCompleteDiscoveryCoverageForClaim(ts *db.ExplorationStore, claimText string) bool
- discoveryCoverageFactPayload · function · L236-L249 — func discoveryCoverageFactPayload(surface string, art DiscoveryArtifact) map[string]any
- recordDiscoveryCoverageFact · function · L251-L265 — func recordDiscoveryCoverageFact(ts *db.ExplorationStore, intentID int64, surface string, art DiscoveryArtifact) (int64, error)
- missingDiscoveryCoverageError · function · L267-L269 — func missingDiscoveryCoverageError(ts *db.ExplorationStore) error
- missingDiscoveryCoverageErrorForClaim · function · L271-L281 — func missingDiscoveryCoverageErrorForClaim(ts *db.ExplorationStore, claimText string) error
