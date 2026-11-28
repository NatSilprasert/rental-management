"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { recallWorkspace } from "@/features/workspace/lastWorkspace";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { FirstWorkspaceForm } from "./FirstWorkspaceForm";

/** Opens the user's workspace, or makes them create one if they have none. */
export function WorkspaceGate() {
  const router = useRouter();
  const { data: workspaces, error, refetch } = useListWorkspaces();

  // Redirect only on a list fetched just now: the cached one may still hold a
  // workspace that was deleted or left. This has to be an effect, because Next
  // keeps visited pages mounted and re-runs effects when one is shown again.
  useEffect(() => {
    let active = true;
    refetch().then(({ data, isError }) => {
      if (!active || isError || !data?.length) return;
      const last = recallWorkspace();
      const target = data.find((w) => w.id === last) ?? data[0];
      router.replace(`/w/${target.id}`);
    });
    return () => {
      active = false;
    };
  }, [refetch, router]);

  if (error) {
    return (
      <div className="flex flex-col items-center gap-3 text-center">
        <p className="text-base text-destructive">{errorMessage(error)}</p>
        <Button variant="outline" onClick={() => refetch()}>
          Try again
        </Button>
      </div>
    );
  }

  if (workspaces?.length === 0) return <FirstWorkspaceForm />;

  return <Skeleton className="h-64 w-full max-w-md rounded-3xl" />;
}
