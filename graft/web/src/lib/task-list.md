# web/src/lib/task-list.ts

- TaskSearch · type · L10-L19 — type TaskSearch = { /** Trimmed, from foldText; empty = no search. */ query: string; /** The goals that were searched, from excerptKey; empty = the list had them all. */ excerpts: string; /** Tasks whose full goal contains the query, found by the server. */ goalIDs: ReadonlySet<string>; /** Why the server did not search the goals; the other fields still match. */ error?: string; };
- foldText · function · L25-L27 — function foldText(s: string): string
- isCurrentSearch · function · L31-L33 — function isCurrentSearch(search: TaskSearch, text: string, excerpts: string): boolean
- matchesTaskSearch · function · L38-L47 — function matchesTaskSearch(task: Task, { query, goalIDs }: TaskSearch): boolean
- excerptKey · function · L51-L54 — function excerptKey(tasks: Task[]): string
- startTaskSearch · function · L60-L86 — function startTaskSearch( text: string, excerpts: string, searchGoals: (query: string, signal: AbortSignal) => Promise<string[]>, onResult: (search: TaskSearch) => void, ): () => void
- loadFullGoal · function · L90-L92 — async function loadFullGoal(task: Task, fetchTask: (id: string) => Promise<Task>): Promise<string>
- LoadedGoal · type · L94-L94 — type LoadedGoal = { hash?: string; goal: string };
- shownGoal · function · L98-L100 — function shownGoal(task: Task, loaded: LoadedGoal | undefined): string
