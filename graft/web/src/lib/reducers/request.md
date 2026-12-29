# web/src/lib/reducers/request.ts

- RequestStatus · type · L6-L6 — type RequestStatus = { pending: boolean; error: string };
- Requests · type · L8-L8 — type Requests<K extends string> = Record<K, RequestStatus>;
- RequestAction · type · L10-L14 — type RequestAction<K extends string> = | { type: "request/started"; key: K } | { type: "request/failed"; key: K; error: string } | { type: "request/finished"; key: K } | { type: "request/errorCleared"; key: K };
- createRequests · function · L18-L20 — function createRequests<K extends string>(keys: readonly K[]): Requests<K>
- isRequestAction · function · L22-L24 — function isRequestAction<K extends string>(action: { type: string }): action is RequestAction<K>
- update · function · L26-L30 — function update<K extends string>(state: Requests<K>, key: K, next: RequestStatus): Requests<K>
- requestReducer · function · L32-L45 — function requestReducer<K extends string>(state: Requests<K>, action: RequestAction<K>): Requests<K>
