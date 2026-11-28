"use client";

import { useSearchParams } from "next/navigation";
import { Button } from "@/components/ui/button";
import { withLocale } from "@/i18n/config";
import { useI18n } from "@/i18n/I18nProvider";
import { Link } from "@/i18n/navigation";

/** Only same-origin relative paths, mirroring the backend's safeRedirect. */
function safeRedirect(p: string | null) {
  return p && p.startsWith("/") && !p.startsWith("//") ? p : "/w";
}

export function LoginForm() {
  const { locale, t } = useI18n();
  const params = useSearchParams();
  // Google sends them back here, so carry the language they are reading now.
  const redirect = withLocale(locale, safeRedirect(params.get("redirect")));
  const error = params.get("error");
  const googleHref = `/api/auth/google/login?redirect=${encodeURIComponent(redirect)}`;

  return (
    <div className="flex flex-col items-center md:items-start gap-6 w-full">
      <Button
        size="lg"
        variant="outline"
        className="h-13 w-full rounded-xl"
        render={<a href={googleHref} />}
        nativeButton={false}
      >
        <GoogleIcon />
        {t.login.google}
      </Button>
      {error && (
        <p
          role="alert"
          className="rounded-md bg-destructive/10 px-4 py-3 text-sm text-destructive"
        >
          {t.login.errors[error as keyof typeof t.login.errors] ?? t.login.errors.signin_failed}
        </p>
      )}
      <p className="text-sm md:text-base text-muted-foreground">
        {t.login.readOur}{" "}
        <Link
          href="/privacy"
          className="font-semibold text-primary hover:underline"
        >
          {t.login.privacyPolicy}
        </Link>
      </p>
    </div>
  );
}

function GoogleIcon() {
  return (
    <svg viewBox="0 0 48 48" aria-hidden className="size-5.5">
      <path fill="#FFC107" d="M43.6 20.1H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 8 3l5.7-5.7C34 6.1 29.3 4 24 4 13 4 4 13 4 24s9 20 20 20 20-9 20-20c0-1.3-.1-2.6-.4-3.9z" />
      <path fill="#FF3D00" d="M6.3 14.7l6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 8 3l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z" />
      <path fill="#4CAF50" d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2c-2 1.5-4.5 2.4-7.2 2.4-5.2 0-9.6-3.3-11.3-7.9l-6.5 5C9.5 39.6 16.2 44 24 44z" />
      <path fill="#1976D2" d="M43.6 20.1H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.6-.4-3.9z" />
    </svg>
  );
}
