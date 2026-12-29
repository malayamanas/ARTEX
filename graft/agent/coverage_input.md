# agent/coverage_input.go

- coverageInput · struct · L15-L18 — coverageInput
- decodeCoverageInput · function · L27-L50 — func decodeCoverageInput(in json.RawMessage) (coverageInput, error)
- coverageObjectFields · function · L54-L67 — func coverageObjectFields(raw json.RawMessage, path string) (map[string]json.RawMessage, error)
- coerceDiscoveryArtifactSlices · function · L82-L115 — func coerceDiscoveryArtifactSlices(art json.RawMessage) (json.RawMessage, error)
- coerceStringSlice · function · L121-L148 — func coerceStringSlice(raw json.RawMessage, path, example string) (json.RawMessage, error)
- coverageDecodeError · function · L152-L162 — func coverageDecodeError(err error) error
- isCoverageJSONNull · function · L164-L166 — func isCoverageJSONNull(raw []byte) bool
- coverageValueKind · function · L171-L189 — func coverageValueKind(t []byte) string
