"use client";

import { createContext, useContext, useEffect } from "react";
import { type Locale, rememberLocale } from "./config";
import { DICTIONARIES, type Dictionary } from "./dictionaries";

const I18nContext = createContext<{ locale: Locale; t: Dictionary } | null>(null);

// Takes only the locale: dictionaries hold functions, which can't be passed
// from a Server Component, so they're imported on this side.
export function I18nProvider({ locale, children }: { locale: Locale; children: React.ReactNode }) {
  useEffect(() => rememberLocale(locale), [locale]);

  return <I18nContext.Provider value={{ locale, t: DICTIONARIES[locale] }}>{children}</I18nContext.Provider>;
}

/** The current language and its text, for Client Components. */
export function useI18n() {
  const ctx = useContext(I18nContext);
  if (!ctx) throw new Error("useI18n must be used inside I18nProvider");
  return ctx;
}
