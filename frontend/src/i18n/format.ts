import type { Locale } from "./config";

// Thai dates use the Buddhist year.
const DATE_LOCALE: Record<Locale, string> = { th: "th-TH", en: "en-GB" };

export const formatDate = (locale: Locale, value: string | Date) =>
  new Date(value).toLocaleDateString(DATE_LOCALE[locale], { dateStyle: "medium" });
