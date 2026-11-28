"use client";

import { Button } from "@/components/ui/button";
import { useGetMe } from "@/lib/api/generated/auth/auth";
import { useSignOut } from "./useSignOut";

/**
 * The way out for someone who signed in with the wrong account, on screens
 * without a top bar. `returnTo` is where signing in again should lead.
 */
export function SignedInAs({ returnTo }: { returnTo?: string }) {
  const { data: me } = useGetMe();
  const signOut = useSignOut(returnTo);
  if (!me) return null;

  return (
    <p className="flex flex-wrap items-center justify-center gap-x-1 text-sm text-muted-foreground">
      <span className="break-all">Signed in as {me.email}</span>
      <Button type="button" variant="link" size="sm" onClick={signOut}>
        Sign out
      </Button>
    </p>
  );
}
