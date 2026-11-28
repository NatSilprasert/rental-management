import { NextResponse, type NextRequest } from "next/server";

// Optimistic check only: it looks for the session cookie so signed-out users
// go straight to /login. The Go API still validates every request.
const SESSION_COOKIE = "session";

export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;
  const hasSession = request.cookies.has(SESSION_COOKIE);

  if (pathname === "/login") {
    return hasSession ? NextResponse.redirect(new URL("/w", request.url)) : NextResponse.next();
  }

  if (!hasSession) {
    const url = new URL("/login", request.url);
    url.searchParams.set("redirect", pathname + search);
    return NextResponse.redirect(url);
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/", "/login", "/onboarding", "/w/:path*", "/invite/:path*"],
};
