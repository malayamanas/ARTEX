# web/src/stores/preferences/preferences-provider.tsx

- readDomState · function · L24-L45 — function readDomState(initial: PreferencesState)
- PreferencesStoreProvider · function · L47-L103 — PreferencesStoreProvider = ({ children, themeMode, themePreset, font, contentLayout, navbarStyle, }: { children: React.ReactNode; themeMode: PreferencesState["themeMode"]; themePreset: PreferencesState["themePreset"]; font: PreferencesState["font"]; contentLayout: PreferencesState["contentLayout"]; navbarStyle: PreferencesState["navbarStyle"]; })
- applyFromMode · function · L77-L88 — applyFromMode = (mode: PreferencesState["themeMode"])
- usePreferencesStore · function · L105-L109 — usePreferencesStore = <T,>(selector: (state: PreferencesState) => T): T
