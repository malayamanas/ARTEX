# web/src/app/(main)/function/findings/_components/asset-tree.tsx

- TreeNode · interface · L50-L55 — interface TreeNode extends FindingAssetNode
- stripBrackets · function · L57-L59 — function stripBrackets(host: string)
- parseAssetURL · function · L61-L67 — function parseAssetURL(raw: string): URL | null
- hostOf · function · L71-L76 — function hostOf(label: string): string
- shortLabel · function · L81-L105 — function shortLabel(node: FindingAssetNode, parent?: FindingAssetNode): string
- buildAssetTree · function · L107-L131 — function buildAssetTree(nodes: FindingAssetNode[]): TreeNode[]
- setDepth · function · L125-L128 — setDepth = (node: TreeNode, depth: number)
- assetPathOf · function · L135-L147 — function assetPathOf(nodes: FindingAssetNode[], key: string | null): (FindingAssetNode & { display: string })[]
- filterTree · function · L151-L162 — function filterTree(nodes: TreeNode[], keyword: string): TreeNode[]
- walk · function · L154-L160 — walk = (node: TreeNode): TreeNode | null
- collectKeys · function · L165-L171 — function collectKeys(nodes: TreeNode[], out: Set<string> = new Set()): Set<string>
- AssetTreeProps · interface · L173-L184 — interface AssetTreeProps
- AssetTree · function · L186-L319 — function AssetTree({ nodes, selected, onSelect, loading, truncated, droppedKinds, findingTotal, onRefresh, }: AssetTreeProps)
- pushRows · function · L242-L257 — pushRows = (list: TreeNode[])
- AssetTreeRow · function · L321-L383 — function AssetTreeRow({ node, open, selected, onToggle, onSelect, }: { node: TreeNode; open: boolean; selected: boolean; onToggle: () => void; onSelect: () => void; })
