# web/src/app/(main)/function/tasks/detail/_state/coverage-graph.reducer.ts

- CoverageGraphData · type · L3-L6 — type CoverageGraphData = { nodes: CoverageGraphNode[]; edges: CoverageGraphEdge[]; };
- CoverageGraphSelection · type · L8-L13 — type CoverageGraphSelection = { /** Asset shown in the asset detail sheet. */ asset: CoverageGraphNode | null; /** Key of the fold node shown in the fold sheet. */ foldId: string | null; };
- CoverageGraphState · type · L15-L22 — type CoverageGraphState = { /** Null until the first successful fetch; a failed refetch keeps the previous data. */ data: CoverageGraphData | null; loading: boolean; /** Fold group id → number of children shown (groups not in the map use the default limit). */ expanded: Map<string, number>; selection: CoverageGraphSelection; };
- CoverageGraphAction · type · L24-L31 — type CoverageGraphAction = | { type: "fetchStarted" } | { type: "fetched"; data: CoverageGraphData } | { type: "fetchFinished" } | { type: "foldExpanded"; groupId: string; defaultShown: number; step: number } | { type: "assetSelected"; asset: CoverageGraphNode | null } | { type: "foldSelected"; foldId: string | null } | { type: "foldItemPicked"; asset: CoverageGraphNode };
- initCoverageGraphState · function · L33-L40 — function initCoverageGraphState(): CoverageGraphState
- coverageGraphReducer · function · L42-L63 — function coverageGraphReducer(state: CoverageGraphState, action: CoverageGraphAction): CoverageGraphState
