# notify/markdown.go

- markdownEscape · function · L52-L69 — func markdownEscape(s string) string
- markdownText · function · L75-L77 — func markdownText(s string, maxRunes int) string
- markdownLabel · function · L81-L81 — func markdownLabel(s string) string
- markdownTitle · function · L94-L105 — func markdownTitle(m Message) string
- markdownBody · function · L118-L166 — func markdownBody(m Message, maxBytes int) (string, int)
- markdownURL · function · L177-L180 — func markdownURL(u string) string
- markdownFooter · function · L183-L188 — func markdownFooter(u, label string) string
- markdownFooterTooLong · function · L192-L194 — func markdownFooterTooLong(footer string, maxBytes int) bool
- markdownFit · function · L200-L213 — func markdownFit(body, footer string, maxBytes int) string
- markdownBatchIntro · function · L225-L253 — func markdownBatchIntro(m Message, items []Item, total int) string
- writeItem · function · L263-L297 — func writeItem(b *strings.Builder, it Item, prefix string, single bool, lim Limits)
