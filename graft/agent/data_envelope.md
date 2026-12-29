# agent/data_envelope.go

- neutraliseDataMarkers · function · L37-L39 — func neutraliseDataMarkers(text string) string
- confusableDataMarkerNeutraliser · struct · L41-L41 — confusableDataMarkerNeutraliser
- Replace · method · L43-L45 — func (confusableDataMarkerNeutraliser) Replace(text string) string
- NeutraliseDataMarker · function · L55-L55 — func NeutraliseDataMarker(text string) string
- neutraliseData · function · L61-L63 — func neutraliseData(content string) string
- dataEnvelope · struct · L67-L67 — dataEnvelope
- newDataEnvelope · function · L70-L74 — func newDataEnvelope() dataEnvelope
- intro · method · L78-L81 — func (e dataEnvelope) intro() string
- wrap · method · L84-L88 — func (e dataEnvelope) wrap(field, content string) string
- frameLessonsBlock · function · L93-L99 — func frameLessonsBlock(block string) string
- FrameTriggerData · function · L104-L107 — func FrameTriggerData(content string) string
- splitMutationLeaseSummaries · function · L127-L159 — func splitMutationLeaseSummaries(v any) (plain, framed []map[string]any, ok bool)
- renderWorkerIntentAssets · function · L164-L174 — func renderWorkerIntentAssets(assets any, env dataEnvelope) string
- renderOverviewSections · function · L194-L378 — func renderOverviewSections(data map[string]any, env dataEnvelope) string
