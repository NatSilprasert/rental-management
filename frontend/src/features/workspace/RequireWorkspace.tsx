"use client";

import { usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";

/**
 * Lets nobody into the app without a workspace: they're sent to onboarding.
 * The API enforces access itself; this only decides which screen to show.
 */
export function RequireWorkspace({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { data: workspaces, error, refetch } = useListWorkspaces();

  // Checked again on every page change, and only a list fetched just now can
  // send someone away: a cached empty one may be from before they joined.
  useEffect(() => {
    let active = true;
    refetch().then(({ data, isError }) => {
      if (active && !isError && data?.length === 0) router.replace("/onboarding");
    });
    return () => {
      active = false;
    };
  }, [pathname, refetch, router]);

  if (workspaces?.length) return children;

  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
      {error ? (
        <>
          <p className="text-base text-destructive">{errorMessage(error)}</p>
          <Button variant="outline" onClick={() => refetch()}>
            Try again
          </Button>
        </>
      ) : (
        <Skeleton className="h-64 w-full max-w-md rounded-xl" />
      )}
    </div>
  );
}
