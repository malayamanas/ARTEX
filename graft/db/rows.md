# db/rows.go

- contextQuerier · interface · L10-L12 — contextQuerier
- queryList · function · L14-L16 — func queryList[T any](q contextQuerier, scan func(*sql.Rows) (T, error), query string, args ...any) ([]T, error)
- queryListContext · function · L18-L33 — func queryListContext[T any](ctx context.Context, q contextQuerier, scan func(*sql.Rows) (T, error), query string, args ...any) ([]T, error)
- inListArgs · function · L35-L44 — func inListArgs(first any, ids []int64) (string, []any)
- scanIDPair · function · L46-L50 — func scanIDPair(rows *sql.Rows) ([2]int64, error)
- queryIDMap · function · L52-L62 — func queryIDMap(q contextQuerier, query string, args ...any) (map[int64]int64, error)
- scanInt64 · function · L64-L68 — func scanInt64(rows *sql.Rows) (int64, error)
- scanString · function · L70-L74 — func scanString(rows *sql.Rows) (string, error)
