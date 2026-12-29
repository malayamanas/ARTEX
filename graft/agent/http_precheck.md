# agent/http_precheck.go

- httpPrecheckHooks · struct · L40-L40 — httpPrecheckHooks
- PreToolUse · method · L42-L49 — func (h httpPrecheckHooks) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte)
- httpCallPart · struct · L53-L59 — httpCallPart
- httpCallProblem · function · L63-L91 — func httpCallProblem(name string, input []byte) string
- rawHTTPCallParts · function · L96-L125 — func rawHTTPCallParts(input []byte) []httpCallPart
- raceHTTPCallParts · function · L127-L135 — func raceHTTPCallParts(input []byte) []httpCallPart
- listedHTTPParts · function · L137-L143 — func listedHTTPParts(reqs []rawHTTPInput) []httpCallPart
- problem · method · L145-L177 — func (p httpCallPart) problem() string
- httpHostProblem · function · L182-L203 — func httpHostProblem(field, rawURL string) (problem, rest string)
- unfilledHost · function · L211-L221 — func unfilledHost(host string) bool
- unfilledTarget · function · L230-L271 — func unfilledTarget(target string) bool
- unfilledName · function · L277-L288 — func unfilledName(open, name string) bool
- placeholderWords · function · L292-L312 — func placeholderWords(name string) []string
- fillInWords · function · L315-L317 — func fillInWords(words []string) bool
- unfilledCredential · function · L331-L346 — func unfilledCredential(name, value string) bool
- credentialPlaceholder · function · L348-L384 — func credentialPlaceholder(v string) bool
