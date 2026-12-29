import { BRAND } from "@/config/brand";
import { t } from "@/i18n";

import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: BRAND,
  version: packageJson.version,
  copyright: `© ${currentYear}, ${BRAND}.`,
  meta: {
    title: t("{brand} — Autonomous Penetration Testing Console"),
    description: t("Console for the LLM-driven autonomous penetration testing system"),
  },
};
