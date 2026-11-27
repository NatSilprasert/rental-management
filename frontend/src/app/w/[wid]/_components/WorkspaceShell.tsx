"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { UserMenu } from "@/features/auth/UserMenu";
import { WorkspaceProvider } from "@/features/workspace/WorkspaceProvider";
import { WorkspaceSwitcher } from "@/features/workspace/WorkspaceSwitcher";
import { ApiError } from "@/lib/api/fetcher";
import { useGetWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { WorkspaceNav } from "./WorkspaceNav";

export function WorkspaceShell({ children }: { children: React.ReactNode }) {
  const { wid } = useParams<{ wid: string }>();
  const { data: workspace, error } = useGetWorkspace(wid);

  if (error) {
    const notFound = error instanceof ApiError && error.status === 404;
    return (
      <main className="flex flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
        <p className="font-medium">{notFound ? "Workspace not found" : "Couldn’t load this workspace"}</p>
        <p className="text-sm text-muted-foreground">
          {notFound ? "It may have been deleted, or you’re no longer a member." : errorMessage(error)}
        </p>
        <Button variant="outline" render={<Link href="/w" />} nativeButton={false}>
          Back to workspaces
        </Button>
      </main>
    );
  }

  if (!workspace) return <WorkspaceShellSkeleton />;

  return (
    <WorkspaceProvider workspace={workspace}>
      <div className="flex flex-1 flex-col">
        <header className="flex h-14 items-center gap-2 border-b px-4">
          <WorkspaceSwitcher />
          <WorkspaceNav />
          <div className="ml-auto">
            <UserMenu />
          </div>
        </header>
        <main className="mx-auto w-full max-w-5xl flex-1 px-6 py-8">{children}</main>
      </div>
    </WorkspaceProvider>
  );
}

export function WorkspaceShellSkeleton() {
  return (
    <div className="flex flex-1 flex-col">
      <div className="h-14 border-b" />
      <div className="mx-auto w-full max-w-5xl p-6">
        <Skeleton className="h-8 w-48" />
      </div>
    </div>
  );
}
