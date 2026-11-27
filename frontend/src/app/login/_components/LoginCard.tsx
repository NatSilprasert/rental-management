"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useDevLogin } from "@/lib/api/generated/auth/auth";
import { errorMessage } from "@/lib/errors";

const ERRORS: Record<string, string> = {
  cancelled: "Sign-in was cancelled.",
  invalid_state: "Your sign-in link expired. Please try again.",
  email_not_verified: "Your Google account email isn't verified.",
  signin_failed: "We couldn't sign you in with Google. Please try again.",
};

const DEV_LOGIN = process.env.NEXT_PUBLIC_DEV_LOGIN === "true";

/** Only same-origin relative paths, mirroring the backend's safeRedirect. */
function safeRedirect(p: string | null) {
  return p && p.startsWith("/") && !p.startsWith("//") ? p : "/w";
}

export function LoginCard() {
  const params = useSearchParams();
  const redirect = safeRedirect(params.get("redirect"));
  const error = params.get("error");
  const googleHref = `/api/auth/google/login?redirect=${encodeURIComponent(redirect)}`;

  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <CardTitle className="text-xl">Sign in</CardTitle>
        <CardDescription>Manage your properties, rooms and LINE chatbot.</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        {error && (
          <p role="alert" className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
            {ERRORS[error] ?? ERRORS.signin_failed}
          </p>
        )}
        <Button size="lg" className="w-full" render={<a href={googleHref} />} nativeButton={false}>
          <GoogleIcon />
          Continue with Google
        </Button>
        {DEV_LOGIN && <DevLoginForm redirect={redirect} />}
      </CardContent>
    </Card>
  );
}

function DevLoginForm({ redirect }: { redirect: string }) {
  const [email, setEmail] = useState("");
  const router = useRouter();
  const login = useDevLogin({
    mutation: { onSuccess: () => router.replace(redirect) },
  });

  return (
    <>
      <div className="flex items-center gap-3 text-xs text-muted-foreground">
        <span className="h-px flex-1 bg-border" />
        dev only
        <span className="h-px flex-1 bg-border" />
      </div>
      <form
        className="flex flex-col gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          login.mutate({ data: { email } });
        }}
      >
        <Label htmlFor="dev-email">Sign in as email</Label>
        <div className="flex gap-2">
          <Input
            id="dev-email"
            type="email"
            required
            placeholder="owner@example.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
          <Button type="submit" variant="outline" disabled={login.isPending}>
            Go
          </Button>
        </div>
        {login.error && <p className="text-sm text-destructive">{errorMessage(login.error)}</p>}
      </form>
    </>
  );
}

function GoogleIcon() {
  return (
    <svg viewBox="0 0 48 48" aria-hidden className="size-4">
      <path fill="#FFC107" d="M43.6 20.1H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 8 3l5.7-5.7C34 6.1 29.3 4 24 4 13 4 4 13 4 24s9 20 20 20 20-9 20-20c0-1.3-.1-2.6-.4-3.9z" />
      <path fill="#FF3D00" d="M6.3 14.7l6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 8 3l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z" />
      <path fill="#4CAF50" d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2c-2 1.5-4.5 2.4-7.2 2.4-5.2 0-9.6-3.3-11.3-7.9l-6.5 5C9.5 39.6 16.2 44 24 44z" />
      <path fill="#1976D2" d="M43.6 20.1H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.6-.4-3.9z" />
    </svg>
  );
}
