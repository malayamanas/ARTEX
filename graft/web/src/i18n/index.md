# web/src/i18n/index.ts

- Locale · type · L13-L13 — type Locale = "tr" | "en" | "es" | "fr" | "id" | "pt-BR" | "zh-CN" | "zh-TW" | "vi";
- Direction · type · L15-L15 — type Direction = "ltr" | "rtl";
- Dictionary · type · L50-L50 — type Dictionary = Record<string, string>;
- detectLocale · function · L75-L99 — function detectLocale(): Locale
- loadDictionary · function · L106-L113 — async function loadDictionary(): Promise<Dictionary | null>
- TVars · type · L126-L126 — type TVars = Record<string, string | number>;
- t · function · L128-L132 — function t(key: string, vars?: TVars): string
- setLocale · function · L134-L142 — function setLocale(next: Locale)
