# web/src/components/_state/finding-traffic-panel.reducer.ts

- FindingTrafficEditor · type · L5-L10 — type FindingTrafficEditor = { binding: FindingTrafficBinding | null; role: TrafficEvidenceRole; note: string; version: number; };
- FindingTrafficPanelState · type · L12-L16 — type FindingTrafficPanelState = { editor: FindingTrafficEditor; adding: boolean; preview: string | null; };
- FindingTrafficPanelAction · type · L18-L22 — type FindingTrafficPanelAction = | { type: "addingChanged"; open: boolean } | { type: "previewChanged"; id: string | null } | { type: "editStarted"; binding: FindingTrafficBinding; version: number } | { type: "editorChanged"; patch: Partial<FindingTrafficEditor> };
- findingTrafficPanelReducer · function · L30-L52 — function findingTrafficPanelReducer( state: FindingTrafficPanelState, action: FindingTrafficPanelAction, ): FindingTrafficPanelState
