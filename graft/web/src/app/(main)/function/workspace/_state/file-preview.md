# web/src/app/(main)/function/workspace/_state/file-preview.ts

- WorkspacePreviewKind · type · L5-L5 — type WorkspacePreviewKind = "image" | "markdown" | "json" | "markup" | "text";
- extension · function · L32-L36 — function extension(path: string): string
- workspaceImageType · function · L39-L41 — function workspaceImageType(path: string): string | null
- workspacePreviewKind · function · L43-L50 — function workspacePreviewKind(path: string): WorkspacePreviewKind
- canHighlight · function · L53-L61 — function canHighlight(content: string): boolean
- decodeTail · function · L73-L85 — function decodeTail(bytes: Uint8Array): string | null
