# chatbridge/outbound.go

- IsSecretFieldName · function · L57-L60 — func IsSecretFieldName(name string) bool
- dropFencedCode · function · L83-L97 — func dropFencedCode(s string) string
- nextFenceRun · function · L101-L115 — func nextFenceRun(s string, i int) (int, int)
- fencedCodeEnd · function · L119-L163 — func fencedCodeEnd(s string, p, n int) int
- fenceLine · function · L167-L180 — func fenceLine(s string, ls int) (int, bool)
- closingLine · function · L185-L199 — func closingLine(s string, ls int, c byte, n int, prefix string, maxPrefix int) (int, bool)
- runLen · function · L201-L207 — func runLen(s string, p int) int
- lineEnd · function · L209-L214 — func lineEnd(s string, p int) int
- MaskSecrets · function · L219-L222 — func MaskSecrets(text string, secrets []string) string
- maskSecretsCheck · function · L224-L254 — func maskSecretsCheck(text string, secrets []string) (string, bool)
- jsonEscapeString · function · L256-L268 — func jsonEscapeString(s string, escapeHTML bool) string
- expandSecretVariants · function · L270-L301 — func expandSecretVariants(secrets []string) []string
- SafeText · function · L306-L309 — func SafeText(text string, secrets []string, maxRunes int) string
- SafeTextCheck · function · L314-L346 — func SafeTextCheck(text string, secrets []string, maxRunes int) (out string, changed bool)
