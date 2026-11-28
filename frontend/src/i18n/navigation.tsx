"use client";

// Next's navigation, aware of the language prefix. Write hrefs and compare
// pathnames without "/th" or "/en"; these add and remove it.
import NextLink from "next/link";
import { usePathname as useNextPathname, useRouter as useNextRouter } from "next/navigation";
import { useMemo } from "react";
import { splitLocale, withLocale } from "./config";
import { useI18n } from "./I18nProvider";

export function Link({ href, ...props }: Omit<React.ComponentProps<typeof NextLink>, "href"> & { href: string }) {
  const { locale } = useI18n();
  return <NextLink {...props} href={withLocale(locale, href)} />;
}

export function useRouter() {
  const router = useNextRouter();
  const { locale } = useI18n();
  // Stable between renders: effects depend on it.
  return useMemo(
    () => ({
      push: (href: string) => router.push(withLocale(locale, href)),
      replace: (href: string) => router.replace(withLocale(locale, href)),
    }),
    [router, locale],
  );
}

export function usePathname() {
  return splitLocale(useNextPathname()).path;
}
