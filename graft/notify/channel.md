# notify/channel.go

- Channel · interface · L14-L55 — Channel
- Get · function · L74-L77 — func Get(kind string) (Channel, bool)
- ValidKind · function · L80-L83 — func ValidKind(kind string) bool
- Kinds · function · L86-L93 — func Kinds() []string
- PermanentError · struct · L100-L100 — PermanentError
- Error · method · L102-L102 — func (e *PermanentError) Error() string
- Unwrap · method · L103-L103 — func (e *PermanentError) Unwrap() error
- Permanent · function · L107-L112 — func Permanent(err error) error
- IsPermanent · function · L115-L118 — func IsPermanent(err error) bool
- cfgString · function · L129-L139 — func cfgString(cfg map[string]any, key string) string
- cfgInt · function · L143-L158 — func cfgInt(cfg map[string]any, key string) int
- cfgBool · function · L161-L171 — func cfgBool(cfg map[string]any, key string) bool
- cfgStrings · function · L175-L195 — func cfgStrings(cfg map[string]any, key string) []string
- cfgMap · function · L199-L217 — func cfgMap(cfg map[string]any, key string) map[string]string
