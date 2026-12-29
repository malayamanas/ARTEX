# sourceintel/sourcemap.go

- IsSourceMap · function · L24-L27 — func IsSourceMap(name string) bool
- splitMapSource · function · L32-L38 — func splitMapSource(file string) (source string, ok bool)
- mapSource · struct · L40-L40 — mapSource
- mapList · type · L44-L44 — mapList[T any] []T
- UnmarshalJSON · method · L46-L59 — func (l *mapList[T]) UnmarshalJSON(raw []byte) error
- unpackSourceMap · function · L63-L101 — func unpackSourceMap(data []byte, maxBytes int64) []mapSource
- part · struct · L64-L67 — part
- mapSourceName · function · L105-L111 — func mapSourceName(raw string) string
