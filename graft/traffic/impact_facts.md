# traffic/impact_facts.go

- RequestValue · struct · L37-L39 — RequestValue
- InHead · method · L42-L42 — func (v RequestValue) InHead() bool
- RequestValues · function · L47-L116 — func RequestValues(x AccessExchange) (values []RequestValue, complete bool)
- unescapedValue · function · L118-L123 — func unescapedValue(s string, unescape func(string) (string, error)) string
- addJSONValues · function · L125-L178 — func addJSONValues(v any, key string, depth int, nodes *int, add func(place, name, value string)) bool
- addMultipart · function · L180-L208 — func addMultipart(body []byte, contentType string, add func(place, name, value string)) bool
- RequestJWTs · function · L211-L220 — func RequestJWTs(x AccessExchange) []string
- PlainAnswer · function · L227-L242 — func PlainAnswer(a AccessAnswer) string
- SameAnswer · function · L246-L250 — func SameAnswer(a AccessAnswer, sentA string, b AccessAnswer, sentB string) bool
- RenderedAnswer · function · L261-L268 — func RenderedAnswer(a AccessAnswer, sent, rendered string, b AccessAnswer, original string) bool
- AlikePages · function · L273-L292 — func AlikePages(a, b ProbePage) (alike, known bool)
- DelaySplit · function · L296-L308 — func DelaySplit(fast, slow []int64) bool
- OpenQuoteErrorIn · function · L323-L325 — func OpenQuoteErrorIn(text string) bool
- BoundQuoteErrorIn · function · L333-L342 — func BoundQuoteErrorIn(text, sent string) bool
- AnySQLErrorIn · function · L352-L354 — func AnySQLErrorIn(text string) bool
- TemplateErrorIn · function · L357-L361 — func TemplateErrorIn(text string) bool
- DeniesAccess · function · L364-L366 — func DeniesAccess(body []byte) bool
- MarkupEcho · function · L380-L419 — func MarkupEcho(a AccessAnswer, sent string) string
