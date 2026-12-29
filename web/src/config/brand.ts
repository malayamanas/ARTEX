// White-label brand configuration — the single source of truth for the product
// name and brand-specific links shown in the UI. Change the values here (or wire
// them to a build-time env / backend value) to rebrand the whole console: the
// name flows into page titles, the sidebar, auth screens, reports and every
// translated string that carries the {brand} placeholder (see i18n/index.ts).
//
// Keep this module import-free so both app-config.ts and i18n/index.ts can read
// it without an import cycle.

// Display name shown to users everywhere.
export const BRAND = "PurpleSpider";

// Lowercase, identifier-safe form used for the default admin account, browser
// storage keys and HTTP header prefixes. Must match the backend brand slug.
export const BRAND_SLUG = "purplespider";

// Optional "a new version is available" link target. Empty hides the prompt's
// link; set it to the brand's releases page to enable it.
export const BRAND_RELEASES_URL = "";
