# web/src/lib/reducers/selection.ts

- SelectionAction · type · L5-L12 — type SelectionAction<K> = | { type: "selection/toggled"; id: K } | { type: "selection/set"; ids: Iterable<K> } /** Check (`selected: true`) or uncheck several ids at once, e.g. a row or a whole page checkbox. */ | { type: "selection/changed"; ids: Iterable<K>; selected: boolean } | { type: "selection/cleared" } /** Drop selected ids that are no longer present (e.g. after a reload). */ | { type: "selection/pruned"; keep: Iterable<K> };
- isSelectionAction · function · L14-L16 — function isSelectionAction<K>(action: { type: string }): action is SelectionAction<K>
- selectionReducer · function · L18-L46 — function selectionReducer<K>(state: Set<K>, action: SelectionAction<K>): Set<K>
