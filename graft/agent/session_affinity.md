# agent/session_affinity.go

- affinityBudgetKey · struct · L26-L26 — affinityBudgetKey
- affinityBudget · struct · L27-L27 — affinityBudget
- affinityProvider · struct · L31-L33 — affinityProvider
- Complete · method · L35-L37 — func (p *affinityProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error)
- Stream · method · L38-L43 — func (p *affinityProvider) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error]
- routeBinding · struct · L45-L48 — routeBinding
- affinityTransport · struct · L49-L55 — affinityTransport
- route · method · L62-L74 — func (t *affinityTransport) route(key, sid string) string
- rotate · method · L75-L97 — func (t *affinityTransport) rotate(key, previous string) string
- RoundTrip · method · L99-L171 — func (t *affinityTransport) RoundTrip(req *http.Request) (*http.Response, error)
- withPromptCacheKey · function · L177-L209 — func withPromptCacheKey(req *http.Request, sid string) (*http.Request, error)
- prefixBody · struct · L211-L214 — prefixBody
- tokenHubSessionExpired · function · L216-L231 — func tokenHubSessionExpired(body []byte) bool
- generationRequest · function · L232-L238 — func generationRequest(req *http.Request, format string) bool
- affinityBaseURL · function · L242-L254 — func affinityBaseURL(format llm.Format, base string) string
- CachePolicy · method · L257-L277 — func (c Config) CachePolicy() (llmpolicy.Policy, error)
- attachAffinity · function · L279-L303 — func attachAffinity(client *http.Client, lc *llm.Config, c Config) (llmpolicy.Policy, error)
