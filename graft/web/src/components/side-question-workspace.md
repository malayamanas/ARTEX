# web/src/components/side-question-workspace.tsx

- ComposerLayout · type · L32-L32 — type ComposerLayout = "inline" | "stacked";
- SideQuestionButton · function · L42-L50 — function SideQuestionButton({ side }: { side: SideQuestions })
- SidePanel · function · L52-L255 — function SidePanel({ side, label, composerLayout, }: { side: SideQuestions; label: string; composerLayout: ComposerLayout; })
- SideQuestionWorkspace · function · L257-L295 — function SideQuestionWorkspace({ side, label, children, composerLayout = "stacked", }: { side: SideQuestions; label: string; children: ReactNode; composerLayout?: ComposerLayout; })
