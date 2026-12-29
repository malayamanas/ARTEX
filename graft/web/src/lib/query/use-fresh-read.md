# web/src/lib/query/use-fresh-read.ts

- retryToast · function · L12-L24 — function retryToast(id: string, message: string, retry: () => Promise<void>)
- ReadOptions · type · L26-L26 — type ReadOptions = { enabled?: boolean; quietAfterSeen?: boolean; silent?: boolean };
- useReadState · function · L28-L58 — function useReadState( queryKey: QueryKey, { enabled = true, quietAfterSeen = false, silent = false }: ReadOptions = {}, ): ReadState
- useFreshRead · function · L60-L62 — function useFreshRead(queryKey: QueryKey, options?: ReadOptions): boolean
