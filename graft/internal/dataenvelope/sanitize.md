# internal/dataenvelope/sanitize.go

- IsInvisible · function · L34-L48 — func IsInvisible(r rune) bool
- isSmuggledRune · function · L50-L54 — func isSmuggledRune(r rune) bool
- foldConfusable · function · L56-L120 — func foldConfusable(r rune) (byte, bool)
- StripSmuggledRunes · function · L126-L159 — func StripSmuggledRunes(s string) string
- NeutraliseChatTokens · function · L164-L169 — func NeutraliseChatTokens(s string) string
- NeutraliseMarkers · function · L176-L244 — func NeutraliseMarkers(text string) string
- SanitizeUntrustedText · function · L251-L255 — func SanitizeUntrustedText(content string) string
