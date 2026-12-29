# db/intent_control_test.go

- TestCompareAndSetIntentStateAllowsSingleWinner · function · L11-L57 — func TestCompareAndSetIntentStateAllowsSingleWinner(t *testing.T)
- TestCancelIntentPreservesTokenMeteringWithoutDoubleCount · function · L59-L192 — func TestCancelIntentPreservesTokenMeteringWithoutDoubleCount(t *testing.T)
- dailyTokenBuckets · function · L194-L200 — func dailyTokenBuckets(items []DailyTokenBucket) map[string]DailyTokenBucket
- assertDailyTokenDelta · function · L202-L213 — func assertDailyTokenDelta(t *testing.T, got, baseline map[string]DailyTokenBucket, at time.Time, input, output, read int)
- assertDailyTokenBucketsEqual · function · L215-L225 — func assertDailyTokenBucketsEqual(t *testing.T, got, want map[string]DailyTokenBucket)
- TestCancelIntentPreservesOutputsYieldedByAnotherIntent · function · L227-L283 — func TestCancelIntentPreservesOutputsYieldedByAnotherIntent(t *testing.T)
