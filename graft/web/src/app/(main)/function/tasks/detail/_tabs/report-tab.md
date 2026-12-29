# web/src/app/(main)/function/tasks/detail/_tabs/report-tab.tsx

- Section · type · L30-L30 — type Section = { title: string; level: number; index: number };
- ReportContents · function · L32-L115 — function ReportContents({ sections, active, jump, }: { sections: Section[]; active: number; jump: (index: number) => void; })
- ReportReader · function · L117-L192 — function ReportReader({ report, viewport }: { report: string; viewport: React.RefObject<HTMLElement | null> })
- jump · function · L162-L170 — function jump(index: number)
- downloadReport · function · L194-L201 — function downloadReport(taskId: string, report: string)
- ReportTab · function · L203-L301 — function ReportTab({ taskId }: { taskId: string })
