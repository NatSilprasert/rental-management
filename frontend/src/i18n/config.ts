// Every page lives under a language prefix: /th/... and /en/...
export const LOCALES = ["th", "en"] as const;
export type Locale = (typeof LOCALES)[number];

/** Used when neither the cookie nor the browser asks for a language we have. */
export const DEFAULT_LOCALE: Locale = "th";

/** Remembers the language last viewed, for links that arrive without a prefix. */
export const LOCALE_COOKIE = "locale";

export const LANGUAGE_NAME: Record<Locale, string> = { th: "ไทย", en: "English" };

export const isLocale = (value: unknown): value is Locale => LOCALES.includes(value as Locale);

export function rememberLocale(locale: Locale) {
  document.cookie = `${LOCALE_COOKIE}=${locale}; path=/; max-age=31536000; samesite=lax`;
}

/** "/en/w/1" → { locale: "en", path: "/w/1" }. `locale` is undefined without a prefix. */
export function splitLocale(pathname: string): { locale?: Locale; path: string } {
  const [, first, ...rest] = pathname.split("/");
  if (!isLocale(first)) return { path: pathname };
  return { locale: first, path: `/${rest.join("/")}` };
}

/**
 * Puts an in-app href ("/w", "/login?redirect=…") under a language, replacing
 * any prefix it already has. Other hrefs are returned unchanged.
 */
export function withLocale(locale: Locale, href: string): string {
  if (!href.startsWith("/") || href.startsWith("//")) return href;
  const end = href.search(/[?#]/);
  const pathname = end === -1 ? href : href.slice(0, end);
  const suffix = end === -1 ? "" : href.slice(end);
  const { path } = splitLocale(pathname);
  return `/${locale}${path === "/" ? "" : path}${suffix}`;
}
