# web/src/lib/api-fetch.ts

- getToken · function · L4-L7 — function getToken(): string | null
- ApiError · class · L12-L19 — class ApiError extends Error
- constructor · method · L14-L18 — constructor(message: string, status: number)
- ForbiddenError · class · L24-L29 — class ForbiddenError extends ApiError
- constructor · method · L25-L28 — constructor(message: string)
- errorMessage · function · L33-L41 — async function errorMessage(r: Response, fallback: string): Promise<string>
- apiFetch · function · L50-L74 — async function apiFetch(path: string, init?: RequestInit): Promise<Response>
- signOut · function · L82-L93 — async function signOut(): Promise<void>
