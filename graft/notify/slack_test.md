# notify/slack_test.go

- slackTestURL · function · L18-L32 — func slackTestURL(t *testing.T, srv *httptest.Server) string
- TestSlackValidate · function · L34-L66 — func TestSlackValidate(t *testing.T)
- TestSlackDeclaresWebhookAsSecretAndDestination · function · L68-L79 — func TestSlackDeclaresWebhookAsSecretAndDestination(t *testing.T)
- TestSlackSendsTextPayload · function · L81-L104 — func TestSlackSendsTextPayload(t *testing.T)
- TestSlackEscapesUntrustedContent · function · L106-L130 — func TestSlackEscapesUntrustedContent(t *testing.T)
- TestSlackKeepsPlainMentionsAsText · function · L132-L160 — func TestSlackKeepsPlainMentionsAsText(t *testing.T)
- TestSlackDigestPacksWithinLimit · function · L162-L187 — func TestSlackDigestPacksWithinLimit(t *testing.T)
- TestSlackErrorClassification · function · L189-L213 — func TestSlackErrorClassification(t *testing.T)
- TestSlackKeepsUntrustedFieldsOnOneLine · function · L215-L234 — func TestSlackKeepsUntrustedFieldsOnOneLine(t *testing.T)
- TestSlackTruncationKeepsEntitiesAndLinks · function · L236-L253 — func TestSlackTruncationKeepsEntitiesAndLinks(t *testing.T)
- TestSlackOmitsOversizedLink · function · L255-L280 — func TestSlackOmitsOversizedLink(t *testing.T)
- TestSlackValidateRequiresTheWebhookShape · function · L282-L299 — func TestSlackValidateRequiresTheWebhookShape(t *testing.T)
