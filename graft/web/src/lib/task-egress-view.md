# web/src/lib/task-egress-view.ts

- TaskEgressEntryLike · type · L14-L22 — type TaskEgressEntryLike = { ts: string; host: string; port: number; resolved_ip: string; protocol: string; decision: string; bytes: number; };
- newestFirstEgressEntries · function · L26-L28 — function newestFirstEgressEntries<T extends TaskEgressEntryLike>(entries: T[], limit: number): T[]
- olderEgressEntriesHidden · function · L33-L35 — function olderEgressEntriesHidden(entryCount: number, shownCount: number, entriesTruncated: boolean): boolean
- egressEntryKey · function · L40-L42 — function egressEntryKey(index: number, entry: TaskEgressEntryLike): string
