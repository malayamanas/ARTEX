# web/src/app/(main)/function/sync/page.tsx

- SSStatus · type · L22-L29 — type SSStatus = { exists: boolean; configured: boolean; enabled: boolean; reachable: boolean; url?: string; tools: string[]; };
- AssetSyncPage · function · L37-L54 — function AssetSyncPage()
- ScopeSentryPanel · function · L56-L89 — function ScopeSentryPanel()
- DataSourceCard · function · L93-L201 — function DataSourceCard({ status, loading, onChanged, }: { status: SSStatus | null; loading: boolean; onChanged: () => void; })
- create · function · L110-L121 — create = async ()
- save · function · L123-L136 — save = async ()
- StatusBadge · function · L203-L219 — function StatusBadge({ status, loading }: { status: SSStatus | null; loading: boolean })
- SyncWorkbench · function · L223-L462 — function SyncWorkbench()
- idOf · function · L249-L249 — idOf = (row: SSProject | SSTask)
- runSync · function · L253-L273 — runSync = async ()
- renderRows · function · L275-L334 — renderRows = ()
- SyncResult · function · L464-L498 — function SyncResult({ result }: { result: Awaited<ReturnType<typeof api.ssSync>> })
