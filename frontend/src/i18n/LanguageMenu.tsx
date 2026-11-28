"use client";

import { ChevronDownIcon, GlobeIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { LANGUAGE_NAME, type Locale, LOCALES, rememberLocale, splitLocale, withLocale } from "./config";
import { useI18n } from "./I18nProvider";

/** Opens the same page in another language. */
function switchLocale(next: Locale) {
  rememberLocale(next);
  const { pathname, search, hash } = window.location;
  // Full load on purpose: <html lang> and every server-rendered text change.
  window.location.assign(withLocale(next, splitLocale(pathname).path) + search + hash);
}

function LanguageOptions() {
  const { locale, t } = useI18n();

  return (
    <DropdownMenuGroup>
      <DropdownMenuLabel>{t.common.language}</DropdownMenuLabel>
      <DropdownMenuRadioGroup value={locale} onValueChange={(next) => next !== locale && switchLocale(next)}>
        {LOCALES.map((option) => (
          <DropdownMenuRadioItem key={option} value={option} lang={option}>
            {LANGUAGE_NAME[option]}
          </DropdownMenuRadioItem>
        ))}
      </DropdownMenuRadioGroup>
    </DropdownMenuGroup>
  );
}

/** The language button, with its list of choices. */
export function LanguageMenu({
  className,
  align = "end",
  variant = "ghost",
  compact = false,
}: {
  className?: string;
  variant?: "ghost" | "outline";
  /** Phones show only the globe and arrow, for crowded bars. */
  compact?: boolean;
  /** Where the list sits under the button; match it to where the button is. */
  align?: "center" | "end";
}) {
  const { locale, t } = useI18n();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant={variant}
            size="sm"
            className={className}
            aria-label={`${t.common.language}: ${LANGUAGE_NAME[locale]}`}
          />
        }
      >
        <GlobeIcon />
        <span className={compact ? "max-sm:hidden" : undefined}>{LANGUAGE_NAME[locale]}</span>
        <ChevronDownIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent align={align}>
        <LanguageOptions />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
