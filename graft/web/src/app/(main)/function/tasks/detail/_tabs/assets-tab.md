# web/src/app/(main)/function/tasks/detail/_tabs/assets-tab.tsx

- firstText · function · L74-L76 — function firstText(values: Array<string | undefined>, fallback: string): string
- assetLabel · function · L78-L95 — function assetLabel(asset: Asset): string
- MethodBadge · function · L97-L109 — function MethodBadge({ method }: { method: string })
- Chips · function · L111-L123 — function Chips({ items, mono }: { items: string[]; mono?: boolean })
- SourceCell · function · L125-L149 — function SourceCell({ asset }: { asset: Asset })
- AssetCard · function · L151-L262 — function AssetCard({ children, cols, loaded, onPage, onSize, page, size, total, }: { children: React.ReactNode; cols: string[]; loaded: boolean; onPage: (page: number) => void; onSize: (size: number) => void; page: number; size: number; total: number; })
- AddTaskAssetsSheet · function · L264-L345 — function AddTaskAssetsSheet({ onAttached, onOpenChange, open, taskId, }: { onAttached: () => void; onOpenChange: (open: boolean) => void; open: boolean; taskId: string; })
- attach · function · L284-L303 — attach = async ()
- AssetsTab · function · L347-L729 — function AssetsTab({ taskId }: { taskId: string })
- load · function · L368-L394 — load = async ()
- remove · function · L414-L427 — remove = async ()
- removeButton · function · L429-L439 — removeButton = (asset: Asset)
