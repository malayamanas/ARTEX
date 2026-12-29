# db/coverage_graph_source_test.go

- sourceGraphFixture · struct · L7-L11 — sourceGraphFixture
- newSourceGraphFixture · function · L14-L37 — func newSourceGraphFixture(t *testing.T, domain string) *sourceGraphFixture
- ingest · method · L39-L45 — func (f *sourceGraphFixture) ingest(host string, cells ...SourceFrontierCell)
- asset · method · L47-L53 — func (f *sourceGraphFixture) asset(typ, url, domain, root string, port int)
- graph · method · L56-L80 — func (f *sourceGraphFixture) graph() (map[string]CoverageGraphNode, map[string]string)
- routeCell · function · L82-L84 — func routeCell(surface string) SourceFrontierCell
- TestCoverageGraphShowsUndiscoveredSourceRoutes · function · L86-L120 — func TestCoverageGraphShowsUndiscoveredSourceRoutes(t *testing.T)
- TestCoverageGraphMarksDiscoveredSourceRoutes · function · L122-L148 — func TestCoverageGraphMarksDiscoveredSourceRoutes(t *testing.T)
- TestCoverageGraphSourceRouteTestedByVerdict · function · L150-L171 — func TestCoverageGraphSourceRouteTestedByVerdict(t *testing.T)
- TestCoverageGraphSourceRouteWithEarlierVerdict · function · L175-L196 — func TestCoverageGraphSourceRouteWithEarlierVerdict(t *testing.T)
- TestCoverageGraphKeepsRuledOutSourceRoute · function · L199-L211 — func TestCoverageGraphKeepsRuledOutSourceRoute(t *testing.T)
- TestCoverageGraphDropsSourceRoutesOutsideCurrentScope · function · L213-L226 — func TestCoverageGraphDropsSourceRoutesOutsideCurrentScope(t *testing.T)
- TestCoverageGraphShowsRoutesOfSourceTasks · function · L228-L243 — func TestCoverageGraphShowsRoutesOfSourceTasks(t *testing.T)
- TestSourceMarkSurvivesMethodMerge · function · L246-L267 — func TestSourceMarkSurvivesMethodMerge(t *testing.T)
