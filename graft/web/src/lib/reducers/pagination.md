# web/src/lib/reducers/pagination.ts

- Pagination · type · L5-L10 — type Pagination = { page: number; size: number; /** 0 or 1, matching the API the page talks to. */ firstPage: 0 | 1; };
- PaginationAction · type · L12-L14 — type PaginationAction = | { type: "pagination/pageChanged"; page: number } | { type: "pagination/sizeChanged"; size: number };
- createPagination · function · L16-L18 — function createPagination(size: number, firstPage: 0 | 1 = 0): Pagination
- isPaginationAction · function · L20-L22 — function isPaginationAction(action: { type: string }): action is PaginationAction
- toFirstPage · function · L25-L27 — function toFirstPage(pagination: Pagination): Pagination
- lastPage · function · L30-L32 — function lastPage(pagination: Pagination, total: number): number
- paginationReducer · function · L34-L44 — function paginationReducer(state: Pagination, action: PaginationAction): Pagination
