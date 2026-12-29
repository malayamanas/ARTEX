# server/report_export_read_failure_test.go

- reportStatsFailure · struct · L19-L22 — reportStatsFailure
- CountsByType · method · L24-L29 — func (f reportStatsFailure) CountsByType() (map[string]int, error)
- CountsByTypeForTask · method · L31-L36 — func (f reportStatsFailure) CountsByTypeForTask(id int64) (map[string]int, error)
- CoverageLedger · method · L38-L43 — func (f reportStatsFailure) CoverageLedger(id int64) (*pgdb.CoverageLedger, error)
- CoverageResidual · method · L45-L50 — func (f reportStatsFailure) CoverageResidual(id int64) (*pgdb.CoverageResidual, error)
- TestReportFailsLoudlyWhenAStatisticsReadFails · function · L55-L102 — func TestReportFailsLoudlyWhenAStatisticsReadFails(t *testing.T)
