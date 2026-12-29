# web/src/lib/reducers/list.ts

- ListState · type · L8-L13 — type ListState<T> = { items: T[]; total: number; loading: boolean; loaded: boolean; };
- ListAction · type · L15-L20 — type ListAction<T> = | { type: "list/loadStarted" } | { type: "list/loaded"; items: T[]; total?: number } | { type: "list/loadFinished" } | { type: "list/loadFailed" } | { type: "list/cleared" };
- createList · function · L22-L24 — function createList<T>(): ListState<T>
- isListAction · function · L26-L28 — function isListAction<T>(action: { type: string }): action is ListAction<T>
- listReducer · function · L30-L43 — function listReducer<T>(state: ListState<T>, action: ListAction<T>): ListState<T>
