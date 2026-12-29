# notify/mask.go

- MaskedValue · function · L33-L39 — func MaskedValue(secret string) string
- IsMasked · function · L43-L43 — func IsMasked(v string) bool
- MaskConfig · function · L53-L79 — func MaskConfig(kind string, cfg map[string]any) map[string]any
- ErrDestinationChangedWithoutCredentials · struct · L85-L88 — ErrDestinationChangedWithoutCredentials
- Error · method · L90-L94 — func (e *ErrDestinationChangedWithoutCredentials) Error() string
- PrepareConfigUpdate · function · L129-L190 — func PrepareConfigUpdate(kind string, stored, incoming map[string]any) (map[string]any, error)
- rejectMaskedInContainers · function · L200-L219 — func rejectMaskedInContainers(incoming map[string]any, secretKeys []string) error
- sameConfigValue · function · L239-L249 — func sameConfigValue(a, b any) bool
- isBlankConfigValue · function · L255-L261 — func isBlankConfigValue(v any) bool
- MergeConfig · function · L281-L299 — func MergeConfig(stored, incoming map[string]any) map[string]any
