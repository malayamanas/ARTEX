# agent/fact_input.go

- factAssetIDSchema · function · L44-L51 — func factAssetIDSchema() map[string]any
- factItemSchema · function · L56-L82 — func factItemSchema() map[string]any
- recordFactSchema · function · L97-L106 — func recordFactSchema() map[string]any
- RepairRecordFactSchema · function · L113-L140 — func RepairRecordFactSchema(stored map[string]any) map[string]any
- recordFactInput · struct · L142-L145 — recordFactInput
- decodeRecordFactInput · function · L152-L185 — func decodeRecordFactInput(in json.RawMessage) (recordFactInput, bool, error)
- checkBatchTopLevel · function · L194-L207 — func checkBatchTopLevel(fields map[string]json.RawMessage, items []map[string]json.RawMessage) error
- exactFactFields · function · L209-L233 — func exactFactFields(in json.RawMessage, topLevel bool) (map[string]json.RawMessage, error)
