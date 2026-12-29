# sourceintel/redact_shapes_test.go

- assembled · function · L13-L13 — func assembled(parts ...string) string
- credentialShapes · function · L15-L31 — func credentialShapes() map[string]string
- TestRedactSecretsCoversEveryCredentialShape · function · L38-L76 — func TestRedactSecretsCoversEveryCredentialShape(t *testing.T)
- TestRedactSecretsIsIdempotent · function · L81-L96 — func TestRedactSecretsIsIdempotent(t *testing.T)
- TestBoundSnippetNeverLeavesACredentialPrefix · function · L100-L112 — func TestBoundSnippetNeverLeavesACredentialPrefix(t *testing.T)
- TestRedactSecretsLeavesOrdinaryTextAlone · function · L116-L132 — func TestRedactSecretsLeavesOrdinaryTextAlone(t *testing.T)
- TestRedactSecretsStructuredAuthorizationAndQuotedKeys · function · L138-L173 — func TestRedactSecretsStructuredAuthorizationAndQuotedKeys(t *testing.T)
- TestRedactSecretsCommaInsideAQueryOrFormValue · function · L179-L197 — func TestRedactSecretsCommaInsideAQueryOrFormValue(t *testing.T)
- TestRedactSecretsSymbolOnlyPassword · function · L202-L218 — func TestRedactSecretsSymbolOnlyPassword(t *testing.T)
- TestRedactSecretsAuthorizationContextStopsAtTheHeaderValue · function · L223-L254 — func TestRedactSecretsAuthorizationContextStopsAtTheHeaderValue(t *testing.T)
- TestRedactSecretsTokenKeyMustEndWithTheWord · function · L258-L271 — func TestRedactSecretsTokenKeyMustEndWithTheWord(t *testing.T)
- TestRedactSecretsAuthorizationContextIsPerLine · function · L277-L291 — func TestRedactSecretsAuthorizationContextIsPerLine(t *testing.T)
- TestRedactSecretsCamelCaseCredentialNames · function · L295-L309 — func TestRedactSecretsCamelCaseCredentialNames(t *testing.T)
- TestRedactSecretsKeepsPublicSignatureMetadata · function · L313-L323 — func TestRedactSecretsKeepsPublicSignatureMetadata(t *testing.T)
- TestRedactSecretsCollapsesTokenHeaderMarkers · function · L327-L337 — func TestRedactSecretsCollapsesTokenHeaderMarkers(t *testing.T)
- TestRedactSecretsRedactsPresignedURLSignature · function · L343-L360 — func TestRedactSecretsRedactsPresignedURLSignature(t *testing.T)
