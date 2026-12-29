# web/src/app/(main)/dashboard/page.tsx

- fmtRel · function · L45-L55 — function fmtRel(ts?: string | number): string
- statusColor · function · L75-L80 — function statusColor(code: number): string
- statusBg · function · L82-L87 — function statusBg(code: number): string
- LiveDot · function · L91-L93 — function LiveDot({ className }: { className?: string })
- SectionTitle · function · L95-L113 — function SectionTitle({ icon: Icon, children, sub, }: { icon: React.ElementType; children: React.ReactNode; sub?: React.ReactNode; })
- DashboardPage · function · L117-L1195 — function DashboardPage()
- load · function · L133-L149 — load = async ()
- load · function · L162-L193 — load = async ()
- load · function · L205-L234 — load = async ()
- Bucket · type · L324-L324 — type Bucket = { input: number; output: number; cacheRead: number; cacheWrite: number; taskCount: number };
- fold · function · L329-L338 — fold = (key: number | null, inp: number, out: number, cr: number, cw: number, addTask: boolean)
- kindLabel · function · L421-L425 — function kindLabel(a: Activity): string
- workerColor · function · L427-L431 — function workerColor(w: string): string
- workerBg · function · L433-L437 — function workerBg(w: string): string
