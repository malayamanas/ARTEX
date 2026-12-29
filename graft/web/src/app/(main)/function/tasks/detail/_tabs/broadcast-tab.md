# web/src/app/(main)/function/tasks/detail/_tabs/broadcast-tab.tsx

- KindMeta · type · L51-L51 — type KindMeta = { label: string; icon: LucideIcon; dot: string; chip: string };
- viewKind · function · L141-L143 — function viewKind(n: TaskNode): string
- summaryOf · function · L156-L171 — function summaryOf(n: TaskNode): string
- prettyPayload · function · L173-L180 — function prettyPayload(raw?: string): string
- relTime · function · L182-L189 — function relTime(ts: number, now: number): string
- NodeStateBadge · function · L199-L215 — function NodeStateBadge({ node }: { node: TaskNode })
- KindChip · function · L217-L222 — function KindChip({ kind }: { kind: string })
- AssetList · function · L226-L255 — function AssetList({ assets, dense = false }: { assets: FindingAsset[]; dense?: boolean })
- RelatedNodeCard · function · L259-L286 — function RelatedNodeCard({ node, assets }: { node: TaskNode; assets: FindingAsset[] })
- RelatedList · function · L289-L336 — function RelatedList({ title, rows, refs, assets, }: { title: string; rows: Array<{ rel: string; id: string }>; refs: Record<string, TaskNode>; assets: Record<string, FindingAsset[]>; })
- BroadcastRow · function · L338-L468 — function BroadcastRow({ node, edges, refs, assets, now, fresh, }: { node: TaskNode; edges: Edge[]; refs: Record<string, TaskNode>; assets: Record<string, FindingAsset[]>; now: number; fresh: boolean; })
- BroadcastTab · function · L470-L751 — function BroadcastTab({ taskId }: { taskId: string })
- load · function · L509-L536 — load = ()
