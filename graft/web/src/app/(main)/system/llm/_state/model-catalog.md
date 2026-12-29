# web/src/app/(main)/system/llm/_state/model-catalog.ts

- ModelPreset · type · L5-L15 — type ModelPreset = { name: string; id: string; format: "anthropic" | "openai-responses" | "compatible"; // ARTEX stores decimal thousands and supports up to 1M tokens. contextK: number; maxOutput?: number; deprecated?: boolean; /** Optional official OpenAI-compatible base URL shown as a one-click suggestion; never auto-filled. */ suggestedBaseUrl?: string; };
- contextLabel · function · L110-L112 — function contextLabel(k: number)
- catalogNeedsBaseUrl · function · L116-L119 — function catalogNeedsBaseUrl({ catalogFormat, format }: Pick<ProfileForm, "catalogFormat" | "format">)
- suggestedBaseUrlFor · function · L124-L128 — function suggestedBaseUrlFor(form: Pick<ProfileForm, "model" | "format" | "baseUrl">)
- profileWindow · function · L132-L147 — function profileWindow(form: Pick<ProfileForm, "cw" | "contextMode" | "model" | "limits">)
- modelLimitsFor · function · L149-L152 — function modelLimitsFor(limits: Record<string, LLMModelLimits> | undefined, model: string)
