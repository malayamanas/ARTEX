# web/src/app/(main)/function/workspace/_components/file-preview.tsx

- downloadFile · function · L25-L29 — function downloadFile(path: string)
- DownloadBar · function · L31-L39 — function DownloadBar({ path }: { path: string })
- WorkspaceNoPreview · function · L42-L51 — function WorkspaceNoPreview({ path, message }: { path: string; message: string })
- HighlightedLine · function · L53-L57 — function HighlightedLine({ line, kind }: { line: string; kind: WorkspacePreviewKind })
- splitLines · function · L59-L64 — function splitLines(content: string): string[]
- WorkspaceTextPreview · function · L73-L153 — function WorkspaceTextPreview({ content, kind, tail, }: { content: string; kind: WorkspacePreviewKind; tail?: { shown: number; total: number }; })
- ImageState · type · L155-L159 — type ImageState = | { status: "loading" } | { status: "ready"; url: string } | { status: "too_large" } | { status: "failed"; error: string };
- WorkspaceImagePreview · function · L166-L217 — function WorkspaceImagePreview({ path, size, type }: { path: string; size: number; type: string })
- TailState · type · L219-L223 — type TailState = | { status: "loading" } | { status: "ready"; text: string; shown: number } | { status: "none" } | { status: "failed"; error: string };
- WorkspaceTailPreview · function · L230-L263 — function WorkspaceTailPreview({ path, size }: { path: string; size: number })
