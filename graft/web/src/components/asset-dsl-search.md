# web/src/components/asset-dsl-search.tsx

- DslSuggestion · interface · L181-L188 — interface DslSuggestion
- endsInsideQuotedValue · function · L199-L201 — function endsInsideQuotedValue(before: string): boolean
- getDslSuggestions · function · L203-L266 — function getDslSuggestions(text: string, cursor: number): DslSuggestion[]
- applyDslSuggestion · function · L268-L271 — function applyDslSuggestion(text: string, s: DslSuggestion): { text: string; cursor: number }
- AssetDslSearch · function · L282-L411 — function AssetDslSearch({ query, onChange, loading, error, count, }: { query: string; onChange: (v: string) => void; loading: boolean; error: string; count?: number; })
- handleChange · function · L309-L313 — handleChange = (e: React.ChangeEvent<HTMLInputElement>)
- handleKeyDown · function · L335-L352 — handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>)
- cursorPos · function · L354-L354 — cursorPos = ()
