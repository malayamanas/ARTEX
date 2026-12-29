# web/src/lib/query/client.ts

- createQueryClient · function · L10-L31 — function createQueryClient()
- WriteOptions · type · L37-L37 — type WriteOptions = { restart?: boolean };
- writeQueryData · function · L39-L46 — async function writeQueryData<T>( client: QueryClient, queryKey: QueryKey, updater: Updater<T | undefined, T | undefined>, options?: WriteOptions, )
- writeQueriesData · function · L48-L62 — async function writeQueriesData<T>( client: QueryClient, filters: QueryFilters, updater: Updater<T | undefined, T | undefined>, { restart = true }: WriteOptions = {}, )
- refreshQueries · function · L64-L67 — async function refreshQueries(client: QueryClient, filters: InvalidateQueryFilters)
