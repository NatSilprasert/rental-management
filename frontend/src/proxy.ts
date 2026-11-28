import { NextResponse, type NextRequest } from "next/server";
import { DEFAULT_LOCALE, isLocale, type Locale, LOCALE_COOKIE, splitLocale, withLocale } from "@/i18n/config";

// Optimistic check only: it looks for the session cookie so signed-out users
// go straight to /login. The Go API still validates every request.
const SESSION_COOKIE = "session";

/** Pages that need a session: "/", "/onboarding", "/w/…" and "/invite/…". */
const SIGNED_IN_ONLY = /^\/($|onboarding$|w($|\/)|invite\/)/;

/** The language last viewed, else the first one the browser asks for that we have. */
function preferredLocale(request: NextRequest): Locale {
  const saved = request.cookies.get(LOCALE_COOKIE)?.value;
  if (isLocale(saved)) return saved;
  // Browsers list languages from most to least wanted: "en-US,en;q=0.9,th;q=0.8".
  const accepted = (request.headers.get("accept-language") ?? "")
    .split(",")
    .map((tag) => tag.trim().slice(0, 2).toLowerCase());
  return accepted.find(isLocale) ?? DEFAULT_LOCALE;
}

export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;
  const { locale, path } = splitLocale(pathname);

  // Links from outside (invitations, the Google sign-in return) have no prefix.
  if (!locale) {
    return NextResponse.redirect(new URL(withLocale(preferredLocale(request), pathname) + search, request.url));
  }

  const hasSession = request.cookies.has(SESSION_COOKIE);

  if (path === "/login") {
    return hasSession ? NextResponse.redirect(new URL(withLocale(locale, "/w"), request.url)) : NextResponse.next();
  }

  if (!hasSession && SIGNED_IN_ONLY.test(path)) {
    const url = new URL(withLocale(locale, "/login"), request.url);
    // Without the prefix, so it follows whichever language they sign in with.
    url.searchParams.set("redirect", path + search);
    return NextResponse.redirect(url);
  }
  return NextResponse.next();
}

// Everything except the API (rewritten to Go), Next's own files and public files.
export const config = { matcher: ["/((?!api/|healthz|_next/|.*\\..*).*)"] };
