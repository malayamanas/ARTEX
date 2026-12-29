# notify/render.go

- TruncateBytes · function · L23-L40 — func TruncateBytes(s string, max int) string
- OneLine · function · L46-L49 — func OneLine(s string, max int) string
- TruncateRunes · function · L59-L71 — func TruncateRunes(s string, max int) string
- TruncateHTML · function · L86-L97 — func TruncateHTML(s string, max int) string
- TruncateHTMLUTF16 · function · L102-L129 — func TruncateHTMLUTF16(s string, max int) string
- trimHTMLTail · function · L144-L157 — func trimHTMLTail(cut string) string
- packItemCount · function · L181-L194 — func packItemCount(items []Item, maxSize, reserve int, footer string, size func(string) int, render func(Item, int) string) int
- byteSize · function · L199-L199 — func byteSize(s string) int
- runeSize · function · L200-L200 — func runeSize(s string) int
- utf16Size · function · L201-L211 — func utf16Size(s string) int
- assetLine · function · L217-L225 — func assetLine(assets []string, limit int) string
- itoa · function · L229-L249 — func itoa(n int) string
- digestLine · function · L253-L258 — func digestLine(it Item, idx int, lim Limits) string
- digestTitle · function · L262-L271 — func digestTitle(m Message, items []Item, total int) string
