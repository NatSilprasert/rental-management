"use client";

import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";
import { DEFAULT_LOCALE, splitLocale, withLocale } from "@/i18n/config";
import { ApiError } from "@/lib/api/fetcher";

// A 401 anywhere means the session is gone: send the user to sign in and
// come back to where they were.
function redirectOnUnauthorized(error: unknown) {
  if (error instanceof ApiError && error.status === 401 && typeof window !== "undefined") {
    const { locale = DEFAULT_LOCALE, path } = splitLocale(window.location.pathname);
    if (!path.startsWith("/login")) {
      const here = path + window.location.search;
      // Full reload on purpose: drops every cached query from the old session.
      window.location.assign(withLocale(locale, `/login?redirect=${encodeURIComponent(here)}`));
    }
  }
}

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({ onError: redirectOnUnauthorized }),
        mutationCache: new MutationCache({ onError: redirectOnUnauthorized }),
        defaultOptions: {
          queries: {
            staleTime: 30_000,
            refetchOnWindowFocus: false,
            retry: (count, error) =>
              !(error instanceof ApiError && error.status >= 400 && error.status < 500) && count < 2,
          },
        },
      }),
  );
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
}
