# web/src/app/(main)/system/llm/_components/retry.tsx

- LayerMeta · type · L43-L59 — type LayerMeta = { title: string; /** Where this retry layer happens and who runs it */ where: string; /** Which errors reach this layer — down to status codes, no guessing */ trigger: string; /** Errors that look similar but do [not] go through this layer, so nobody thinks it is a bug after seeing no effect */ skips?: string; desc: string; attemptsLabel: string; /** Default attempts when left empty, used for the placeholder */ defAttempts: number; /** Default interval strategy when left empty, used for the placeholder */ defInterval: string; /** Meaning of entering -1 for attempts */ offHint: string; };
- LayerKey · type · L145-L145 — type LayerKey = keyof typeof RETRY_LAYERS;
- NumField · function · L148-L183 — function NumField({ id, value, onChange, placeholder, min, }: { id: string; value: number; onChange: (n: number) => void; placeholder: string; min: number; })
- RetryRuleFields · function · L186-L254 — function RetryRuleFields({ layer, idPrefix, value, onChange, compact, }: { layer: LayerKey; idPrefix: string; value: LLMRetryRule; onChange: (r: LLMRetryRule) => void; /** true = compact version inside the profile drawer: skips the expanded explanations, keeping only the "which errors reach this layer" line */ compact?: boolean; })
- ProfileRetryFields · function · L257-L287 — function ProfileRetryFields({ value, onChange, }: { value: LLMRetryOverride; onChange: (o: LLMRetryOverride) => void; })
- RetryPolicyPanel · function · L290-L368 — function RetryPolicyPanel()
- save · function · L313-L316 — function save()
- set · function · L318-L318 — set = (k: LayerKey)
