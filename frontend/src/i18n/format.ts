import type { Locale } from "./config";

// Thai dates use the Buddhist year.
const DATE_LOCALE: Record<Locale, string> = { th: "th-TH", en: "en-GB" };

export const formatDate = (locale: Locale, value: string | Date) =>
  new Date(value).toLocaleDateString(DATE_LOCALE[locale], { dateStyle: "medium" });

const NUMBER_LOCALE: Record<Locale, string> = { th: "th-TH", en: "en-GB" };

/** Money arrives in satang (1/100 baht). */
export const formatBaht = (locale: Locale, satang: number) =>
  new Intl.NumberFormat(NUMBER_LOCALE[locale], {
    style: "currency",
    currency: "THB",
    currencyDisplay: "narrowSymbol",
    maximumFractionDigits: satang % 100 === 0 ? 0 : 2,
  }).format(satang / 100);

export const formatNumber = (locale: Locale, value: number) =>
  new Intl.NumberFormat(NUMBER_LOCALE[locale], { maximumFractionDigits: 2 }).format(value);

/** A "YYYY-MM-DD" date from the API, read as a calendar day (not shifted by time zone). */
export const formatDay = (locale: Locale, day: string) =>
  new Date(`${day}T00:00:00`).toLocaleDateString(DATE_LOCALE[locale], { dateStyle: "medium" });

/** The time of day, as a chat shows beside a message. */
export const formatTime = (locale: Locale, value: Date) =>
  value.toLocaleTimeString(DATE_LOCALE[locale], { hour: "numeric", minute: "2-digit" });
