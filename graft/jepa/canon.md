# jepa/canon.go

- Request · struct · L30-L35 — Request
- Observation · struct · L40-L55 — Observation
- Action · struct · L60-L68 — Action
- Credentials · struct · L72-L79 — Credentials
- ActionOf · function · L103-L175 — func ActionOf(req Request) (Action, []string)
- CredentialsOf · function · L178-L203 — func CredentialsOf(reqHeaders, respHeaders []Header) Credentials
- secretBucket · function · L208-L219 — func secretBucket(s string) int
- authTier · function · L223-L234 — func authTier(headers []Header) int
- BlockOf · function · L239-L249 — func BlockOf(status int, checkpoint bool) string
- headerValue · function · L251-L258 — func headerValue(headers []Header, name string) string
- methodName · function · L260-L268 — func methodName(m string) string
- payloadFamily · function · L270-L282 — func payloadFamily(values []string) string
- jsonLeaves · function · L286-L317 — func jsonLeaves(dec *json.Decoder, name string, depth int, note func(name string, vals ...string)) bool
- clip · function · L319-L324 — func clip(s string, n int) string
