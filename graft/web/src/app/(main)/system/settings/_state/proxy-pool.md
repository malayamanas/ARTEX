# web/src/app/(main)/system/settings/_state/proxy-pool.ts

- failedApplySteps · function · L7-L10 — function failedApplySteps(applied: ProxyPoolApplied | undefined): (keyof Omit<ProxyPoolApplied, "saved">)[]
- canActivate · function · L18-L20 — function canActivate(e: ProxyPoolEntry): boolean
- reapplyStillCurrent · function · L27-L29 — function reapplyStillCurrent(id: number, fresh: Pick<Settings, "global_proxy_pool_entry">): boolean
- canDisableOrDelete · function · L32-L34 — function canDisableOrDelete(e: ProxyPoolEntry): boolean
- isMasked · function · L42-L44 — function isMasked(v: string): boolean
- typedOverMask · function · L56-L59 — function typedOverMask(v: string): boolean
- holdsMask · function · L62-L64 — function holdsMask(v: string): boolean
- LastCheck · type · L66-L66 — type LastCheck = "never" | "ok" | "failed";
- lastCheck · function · L68-L71 — function lastCheck(e: ProxyPoolEntry): LastCheck
- editPatch · function · L78-L88 — function editPatch( e: ProxyPoolEntry, form: { label: string; address: string }, ): { label?: string; address?: string } | null
