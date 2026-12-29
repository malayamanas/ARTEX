# web/src/app/(main)/_components/sidebar/layout-controls.tsx

- LayoutControls · function · L30-L363 — function LayoutControls({ open, onOpenChange, side = "right", children, }: { readonly open: boolean; readonly onOpenChange: (open: boolean) => void; readonly side?: "right" | "top"; readonly children: ReactNode; })
- onThemePresetChange · function · L75-L79 — onThemePresetChange = (preset: ThemePreset)
- onThemeModeChange · function · L81-L85 — onThemeModeChange = (mode: ThemeMode | "")
- onContentLayoutChange · function · L87-L92 — onContentLayoutChange = (layout: ContentLayout | "")
- onNavbarStyleChange · function · L94-L99 — onNavbarStyleChange = (style: NavbarStyle | "")
- onSidebarStyleChange · function · L101-L106 — onSidebarStyleChange = (value: SidebarVariant | "")
- onSidebarCollapseModeChange · function · L108-L113 — onSidebarCollapseModeChange = (value: SidebarCollapsible | "")
- onFontChange · function · L115-L120 — onFontChange = (value: FontKey | "")
- handleRestore · function · L122-L130 — handleRestore = ()
