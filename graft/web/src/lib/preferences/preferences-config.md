# web/src/lib/preferences/preferences-config.ts

- PreferencePersistence · type · L19-L19 — type PreferencePersistence = "none" | "client-cookie" | "server-cookie" | "localStorage";
- PreferenceValueMap · type · L24-L32 — type PreferenceValueMap = { theme_mode: ThemeMode; theme_preset: ThemePreset; font: FontKey; content_layout: ContentLayout; navbar_style: NavbarStyle; sidebar_variant: SidebarVariant; sidebar_collapsible: SidebarCollapsible; };
- PreferenceKey · type · L34-L34 — type PreferenceKey = keyof PreferenceValueMap;
- LayoutCriticalKey · type · L41-L41 — type LayoutCriticalKey = (typeof LAYOUT_CRITICAL_KEYS)[number];
- NonCriticalKey · type · L46-L46 — type NonCriticalKey = Exclude<PreferenceKey, LayoutCriticalKey>;
- LayoutCriticalPersistence · type · L52-L52 — type LayoutCriticalPersistence = Exclude<PreferencePersistence, "localStorage">;
- PreferencePersistenceConfig · type · L59-L63 — type PreferencePersistenceConfig = { [K in LayoutCriticalKey]: LayoutCriticalPersistence; } & { [K in NonCriticalKey]: PreferencePersistence; };
