# web/src/hooks/record-history-cache.ts

- RecordHistoryEntry · type · L1-L1 — type RecordHistoryEntry = { id: string | number };
- createRecordHistoryCache · function · L3-L28 — function createRecordHistoryCache(limit = 100)
- get · method · L7-L9 — get<T extends RecordHistoryEntry>(cacheKey: string): T | undefined
- remember · method · L10-L18 — remember<T extends RecordHistoryEntry>(cacheKey: string, row: T): void
- evict · method · L19-L26 — evict<T extends RecordHistoryEntry>(prefix: string, predicate?: (row: T) => boolean): void
