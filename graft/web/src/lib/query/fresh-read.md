# web/src/lib/query/fresh-read.ts

- ReadState · type · L9-L9 — type ReadState = { fresh: boolean; seen: boolean };
- FreshReadHandlers · type · L11-L14 — type FreshReadHandlers = { onChange: (queryKey: QueryKey, state: ReadState) => void; onFailed: (queryKey: QueryKey, error: Error, retry: () => Promise<void>) => void; };
- watchFreshRead · function · L16-L46 — function watchFreshRead( client: QueryClient, queryKey: QueryKey, { onChange, onFailed }: FreshReadHandlers, { exact = true }: { exact?: boolean } = {}, )
- read · function · L23-L23 — read = ()
- retry · function · L37-L40 — retry = ()
