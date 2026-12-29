# web/src/app/(main)/_components/sidebar/search-dialog.tsx

- SearchItem · type · L24-L32 — type SearchItem = { id: string; group: string; label: string; url: string; icon?: NavMainItem["icon"]; disabled?: boolean; newTab?: boolean; };
- getSubItemGroup · function · L36-L38 — function getSubItemGroup(groupLabel: string | undefined, itemTitle: string)
- getAvailableItems · function · L67-L69 — function getAvailableItems(items: SearchItem[])
- isSearchShortcut · function · L73-L75 — function isSearchShortcut(e: KeyboardEvent)
- groupBy · function · L77-L83 — function groupBy(items: SearchItem[])
- SearchDialog · function · L85-L172 — function SearchDialog()
- down · function · L91-L99 — down = (e: KeyboardEvent)
- handleOpenChange · function · L104-L107 — handleOpenChange = (value: boolean)
- handleSelect · function · L109-L117 — handleSelect = (item: SearchItem)
- renderGroups · function · L119-L139 — renderGroups = (items: SearchItem[])
