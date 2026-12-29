# web/src/components/_state/traffic-picker-dialog.reducer.ts

- TrafficPickerFilters · type · L14-L19 — type TrafficPickerFilters = { host: string; /** "all" or an HTTP method. */ method: string; query: string; };
- TrafficPickerState · type · L21-L27 — type TrafficPickerState = { filters: TrafficPickerFilters; pagination: Pagination; /** Traffic IDs checked for binding; kept across pages. */ selected: Set<string>; preview: string | null; };
- TrafficPickerAction · type · L29-L33 — type TrafficPickerAction = | PaginationAction | { type: "filtersChanged"; patch: Partial<TrafficPickerFilters> } | { type: "selectionChanged"; ids: string[]; checked: boolean } | { type: "previewChanged"; id: string | null };
- createTrafficPickerState · function · L36-L43 — function createTrafficPickerState(): TrafficPickerState
- trafficPickerReducer · function · L45-L66 — function trafficPickerReducer(state: TrafficPickerState, action: TrafficPickerAction): TrafficPickerState
