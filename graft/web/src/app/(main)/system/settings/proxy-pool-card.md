# web/src/app/(main)/system/settings/proxy-pool-card.tsx

- errMsg · function · L74-L74 — errMsg = (e: unknown)
- checkToast · function · L76-L92 — function checkToast(label: string, c: ProxyCheckResult)
- appliedToast · function · L96-L109 — function appliedToast(e: ProxyPoolEntry)
- EntryForm · type · L111-L111 — type EntryForm = { label: string; address: string };
- Editing · type · L112-L112 — type Editing = { entry: ProxyPoolEntry | null; form: EntryForm } | null;
- ProxyPoolCard · function · L124-L497 — function ProxyPoolCard()
- refresh · function · L150-L150 — refresh = ()
- mutate · function · L161-L165 — mutate = (run: () => Promise<void>, onError: (e: Error) => void = (e) => toast.error(errMsg(e)))
- mutateOnRoute · function · L168-L174 — mutateOnRoute: typeof mutate = (run, onError)
- current · function · L178-L182 — current = (id: number)
- activate · function · L184-L201 — activate = (e: ProxyPoolEntry)
- check · function · L203-L207 — check = (e: ProxyPoolEntry)
- setEnabled · function · L209-L212 — setEnabled = (e: ProxyPoolEntry, enabled: boolean)
- remove · function · L214-L220 — remove = (id: number)
- saveEdit · function · L223-L257 — saveEdit = ()
- saveCheckURL · function · L259-L273 — saveCheckURL = (value: string)
- setForm · function · L276-L276 — setForm = (patch: Partial<EntryForm>)
