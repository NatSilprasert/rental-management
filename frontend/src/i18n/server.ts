import { notFound } from "next/navigation";
import { lang } from "next/root-params";
import { isLocale } from "./config";
import { DICTIONARIES } from "./dictionaries";

/** The page's language and text, for Server Components. Client ones use `useI18n`. */
export async function getI18n() {
  const locale = await lang();
  if (!isLocale(locale)) notFound();
  return { locale, t: DICTIONARIES[locale] };
}
