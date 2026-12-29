# notify/limits_test.go

- limitsItem · function · L22-L28 — func limitsItem() Item
- feishuContent · function · L31-L42 — func feishuContent(t *testing.T, m Message, idx int) string
- limitsRenderings · function · L47-L61 — func limitsRenderings(t *testing.T, m Message) map[string]string
- TestMessageLimitsApplyToSinglePush · function · L63-L106 — func TestMessageLimitsApplyToSinglePush(t *testing.T)
- TestMessageLimitsApplyToDigestAssets · function · L112-L128 — func TestMessageLimitsApplyToDigestAssets(t *testing.T)
- TestFeishuUntruncatedItemStaysWithinBodyLimit · function · L135-L184 — func TestFeishuUntruncatedItemStaysWithinBodyLimit(t *testing.T)
- TestTelegramLongEscapedSummaryEndsWithEllipsis · function · L186-L200 — func TestTelegramLongEscapedSummaryEndsWithEllipsis(t *testing.T)
- telegramUTF16Len · function · L202-L208 — func telegramUTF16Len(s string) int
- TestTelegramDigestFitsUTF16Limit · function · L210-L219 — func TestTelegramDigestFitsUTF16Limit(t *testing.T)
- TestTelegramEmojiMessageFitsUTF16Limit · function · L221-L236 — func TestTelegramEmojiMessageFitsUTF16Limit(t *testing.T)
