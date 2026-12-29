# db/coverage_methods_test.go

- TestMethodVectorAndSurface · function · L9-L39 — func TestMethodVectorAndSurface(t *testing.T)
- methodFixture · struct · L41-L47 — methodFixture
- newMethodFixture · function · L49-L76 — func newMethodFixture(t *testing.T, domain string, methods ...string) *methodFixture
- addMethods · method · L78-L85 — func (f *methodFixture) addMethods(methods ...string)
- refresh · method · L87-L92 — func (f *methodFixture) refresh()
- cells · method · L95-L104 — func (f *methodFixture) cells() []string
- expect · method · L106-L112 — func (f *methodFixture) expect(when string, want ...string)
- record · method · L114-L129 — func (f *methodFixture) record(e CoverageEntry)
- TestCoverageCellsPerMethodPG · function · L133-L163 — func TestCoverageCellsPerMethodPG(t *testing.T)
- TestUnprovenResultLeavesTheFrontierPG · function · L167-L195 — func TestUnprovenResultLeavesTheFrontierPG(t *testing.T)
- TestCellsSeededWithoutMethodsPG · function · L200-L234 — func TestCellsSeededWithoutMethodsPG(t *testing.T)
