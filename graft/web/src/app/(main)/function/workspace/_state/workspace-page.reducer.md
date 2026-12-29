# web/src/app/(main)/function/workspace/_state/workspace-page.reducer.ts

- WorkspaceEditorMode · type · L4-L4 — type WorkspaceEditorMode = "preview" | "edit";
- SaveSnapshot · type · L7-L7 — type SaveSnapshot = Readonly<{ content: string }>;
- WorkspaceEditor · type · L10-L17 — type WorkspaceEditor = { file: WorkspaceFile; content: string; dirty: boolean; /** A file opens in preview; the preview shows unsaved edits too. */ mode: WorkspaceEditorMode; saving: SaveSnapshot | null; };
- WorkspaceMkdir · type · L20-L23 — type WorkspaceMkdir = { open: boolean; name: string; };
- PendingDirectory · type · L25-L25 — type PendingDirectory = { status: "loading" };
- Directory · type · L26-L29 — type Directory = | PendingDirectory | { status: "ready"; entries: WorkspaceEntry[] } | { status: "failed"; error: string };
- WorkspacePageState · type · L31-L37 — type WorkspacePageState = { /** Requested URL path, which can differ from the server's normalized path. */ path: string; directory: Directory; editor: WorkspaceEditor | null; mkdir: WorkspaceMkdir; };
- WorkspacePageAction · type · L39-L51 — type WorkspacePageAction = | { type: "refreshDirectory"; path: string } | { type: "pathChanged"; path: string } | { type: "directoryLoaded"; request: PendingDirectory; entries: WorkspaceEntry[] } | { type: "directoryFailed"; request: PendingDirectory; error: string } | { type: "fileOpened"; file: WorkspaceFile } | { type: "editorClosed" } | { type: "editorModeChanged"; mode: WorkspaceEditorMode } | { type: "editorContentChanged"; content: string } | { type: "saveStarted" | "saveSucceeded" | "saveFailed"; snapshot: SaveSnapshot } | { type: "mkdirOpenChanged"; open: boolean } | { type: "mkdirNameChanged"; name: string } | { type: "directoryCreated"; mkdir: WorkspaceMkdir };
- withEditor · function · L60-L66 — function withEditor( state: WorkspacePageState, patch: (editor: WorkspaceEditor) => WorkspaceEditor, ): WorkspacePageState
- workspacePageReducer · function · L68-L126 — function workspacePageReducer(state: WorkspacePageState, action: WorkspacePageAction): WorkspacePageState
