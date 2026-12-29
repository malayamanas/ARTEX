# web/src/app/(main)/system/notify/_state/delivery-list.reducer.ts

- DeliveryFilters · type · L14-L19 — type DeliveryFilters = { /** undefined = all channels. */ channelID: number | undefined; /** Delivery state; undefined = all states. */ state: string | undefined; };
- DeliveryListState · type · L21-L25 — type DeliveryListState = { filters: DeliveryFilters; /** 1-based, fixed size. */ pagination: Pagination; };
- DeliveryListAction · type · L27-L31 — type DeliveryListAction = | PaginationAction | { type: "filtersChanged"; patch: Partial<DeliveryFilters> } | { type: "pageStepped"; delta: number } | { type: "pageClamped"; total: number };
- deliveryListReducer · function · L38-L67 — function deliveryListReducer(state: DeliveryListState, action: DeliveryListAction): DeliveryListState
