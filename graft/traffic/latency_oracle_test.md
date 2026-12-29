# traffic/latency_oracle_test.go

- blindExtraction · function · L10-L23 — func blindExtraction(secret string, fast, slow func() int64) []int64
- between · function · L25-L27 — func between(r *rand.Rand, low, high int64) func() int64
- mixed · function · L29-L37 — func mixed(r *rand.Rand, slowShare float64, n int, fast, slow func() int64) []int64
- bashStop · function · L41-L54 — func bashStop(t *testing.T, durations []int64) int
- trackerStop · function · L57-L67 — func trackerStop(durations []int64) int
- TestLatencyOracleIsNotStagnation · function · L69-L93 — func TestLatencyOracleIsNotStagnation(t *testing.T)
- TestRandomLatencyOracleIsNotStagnation · function · L98-L122 — func TestRandomLatencyOracleIsNotStagnation(t *testing.T)
- TestSlowServerLoopIsStillStopped · function · L125-L168 — func TestSlowServerLoopIsStillStopped(t *testing.T)
- TestRareSlowAnswersDoNotHideALoop · function · L171-L181 — func TestRareSlowAnswersDoNotHideALoop(t *testing.T)
- TestLoopAfterAnExtractionIsStopped · function · L185-L205 — func TestLoopAfterAnExtractionIsStopped(t *testing.T)
- TestLatencyOracleAfterAWarning · function · L209-L240 — func TestLatencyOracleAfterAWarning(t *testing.T)
