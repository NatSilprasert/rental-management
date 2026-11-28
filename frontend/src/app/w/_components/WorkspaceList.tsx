"use client";

import { Building2Icon, ChevronRightIcon, PlusIcon } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { CreateWorkspaceDialog } from "@/features/workspace/CreateWorkspaceDialog";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { ROLE_LABEL } from "@/lib/roles";

export function WorkspaceList() {
  const { data: workspaces, isPending, error } = useListWorkspaces();
  const [creating, setCreating] = useState(false);

  return (
    <section className="flex flex-col gap-6">
      <div className="flex items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-semibold">Workspaces</h1>
          <p className="text-base text-muted-foreground">Pick a business to manage, or create a new one.</p>
        </div>
        {!!workspaces?.length && (
          <Button onClick={() => setCreating(true)}>
            <PlusIcon />
            New workspace
          </Button>
        )}
      </div>

      {isPending && (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-20 rounded-3xl" />
          <Skeleton className="h-20 rounded-3xl" />
        </div>
      )}

      {error && <p className="text-sm text-destructive">{errorMessage(error)}</p>}

      {workspaces?.length === 0 && (
        <div className="flex flex-col items-center gap-3 rounded-3xl border-2 border-dashed bg-card px-6 py-14 text-center">
          <Building2Icon className="size-8 text-muted-foreground" />
          <div>
            <p className="text-xl font-semibold">No workspaces yet</p>
            <p className="text-base text-muted-foreground">
              Create one for your hotel, condo or apartment, or open an invite link from your team.
            </p>
          </div>
          <Button onClick={() => setCreating(true)}>
            <PlusIcon />
            Create workspace
          </Button>
        </div>
      )}

      {!!workspaces?.length && (
        <ul className="divide-y overflow-hidden rounded-3xl border-2 bg-card">
          {workspaces.map((w) => (
            <li key={w.id}>
              <Link href={`/w/${w.id}`} className="flex items-center gap-3 px-6 py-5 hover:bg-muted/50 sm:px-8">
                <span className="flex-1 truncate font-semibold">{w.name}</span>
                <Badge variant="secondary">{ROLE_LABEL[w.role]}</Badge>
                <ChevronRightIcon className="size-4 text-muted-foreground" />
              </Link>
            </li>
          ))}
        </ul>
      )}

      <CreateWorkspaceDialog open={creating} onOpenChange={setCreating} />
    </section>
  );
}
