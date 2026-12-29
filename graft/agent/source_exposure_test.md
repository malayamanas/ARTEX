# agent/source_exposure_test.go

- exposureTask · function · L21-L31 — func exposureTask(t *testing.T, id int64) context.Context
- readSource · function · L33-L40 — func readSource(t *testing.T, f *confinedFixture, ctx context.Context, input string) string
- measuredExposure · function · L43-L53 — func measuredExposure(t *testing.T, id int64) map[string]any
- TestSourceExposureCountsWhatReadReturned · function · L68-L116 — func TestSourceExposureCountsWhatReadReturned(t *testing.T)
- TestSourceExposureLeavesOutWhatWasCut · function · L119-L145 — func TestSourceExposureLeavesOutWhatWasCut(t *testing.T)
- TestExposedFileRanges · function · L147-L171 — func TestExposedFileRanges(t *testing.T)
- exposureFile · function · L173-L176 — func exposureFile(name, content string) sourceintel.SourceFile
- TestSourceExposureCountsACopyOnce · function · L179-L192 — func TestSourceExposureCountsACopyOnce(t *testing.T)
- TestSourceExposureFromAnIngestedSurface · function · L194-L216 — func TestSourceExposureFromAnIngestedSurface(t *testing.T)
- TestSourceExposureListIsBounded · function · L218-L230 — func TestSourceExposureListIsBounded(t *testing.T)
- TestSourceExposureListOrder · function · L232-L244 — func TestSourceExposureListOrder(t *testing.T)
- TestSourceExposureLimits · function · L246-L265 — func TestSourceExposureLimits(t *testing.T)
- TestSourceExposureScansSparingly · function · L269-L333 — func TestSourceExposureScansSparingly(t *testing.T)
- TestSourceExposureWithoutAMeasure · function · L336-L358 — func TestSourceExposureWithoutAMeasure(t *testing.T)
- TestSourceScanSurvivesAPanic · function · L361-L376 — func TestSourceScanSurvivesAPanic(t *testing.T)
- TestSourceExposureIsRaceFree · function · L378-L399 — func TestSourceExposureIsRaceFree(t *testing.T)
- TestSourceExposureInTheOverviews · function · L403-L420 — func TestSourceExposureInTheOverviews(t *testing.T)
- TestSourceExposureInGraphOverviewData · function · L422-L440 — func TestSourceExposureInGraphOverviewData(t *testing.T)
