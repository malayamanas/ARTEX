# web/src/app/(main)/dashboard/_state/token-chart.ts

- firstTokenDay · function · L6-L10 — function firstTokenDay(days: TokenDays, now = Date.now()): string
- DailyFilter · type · L12-L18 — type DailyFilter = { /** First UTC day to include, from firstTokenDay. */ cutoff: string; tab: TokenTab; /** Records without a profile of their own count toward the default one. */ defaultProfileId: number | null; };
- TokenRecord · type · L20-L26 — type TokenRecord = { date: string; profileId: number | null; input: number; output: number; cacheRead: number; };
- dailyBars · function · L29-L45 — function dailyBars(records: TokenRecord[], { cutoff, tab }: DailyFilter)
- dailyTokensOld · function · L48-L57 — function dailyTokensOld(tasks: Task[], conversations: ConvTokenSummary[], filter: DailyFilter)
- dailyTokensNew · function · L60-L73 — function dailyTokensNew( daily: UsageStats["daily"], profileIdByName: ReadonlyMap<string, number>, filter: DailyFilter, )
