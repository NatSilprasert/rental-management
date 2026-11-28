"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { Brand } from "@/components/Brand";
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
        <p className="text-xl font-semibold">{notFound ? "Workspace not found" : "Couldn’t load this workspace"}</p>
        <p className="text-base text-muted-foreground">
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
        <header className="flex h-20 items-center gap-2 border-b bg-card px-4 lg:px-16">
          <Brand href="/w" className="px-2" />
          <span aria-hidden className="h-5 w-px bg-border" />
          <WorkspaceSwitcher />
          <WorkspaceNav />
          <div className="ml-auto shrink-0">
            <UserMenu />
          </div>
        </header>
        <main className="mx-auto w-full max-w-page flex-1 px-6 py-12">{children}</main>
      </div>
    </WorkspaceProvider>
  );
}

export function WorkspaceShellSkeleton() {
  return (
    <div className="flex flex-1 flex-col">
      <div className="h-20 border-b bg-card" />
      <div className="mx-auto w-full max-w-page px-6 py-12">
        <Skeleton className="h-11 w-48" />
      </div>
    </div>
  );
}
