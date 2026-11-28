"use client";

import Link from "next/link";
import { useParams, usePathname } from "next/navigation";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { rememberWorkspace } from "@/features/workspace/lastWorkspace";
import { WorkspaceProvider } from "@/features/workspace/WorkspaceProvider";
import { ApiError } from "@/lib/api/fetcher";
import { useGetWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { Sidebar } from "./Sidebar";
import { useSidebarCollapsed } from "./sidebarState";
import { TopBar } from "./TopBar";

export function WorkspaceShell({ children }: { children: React.ReactNode }) {
  const { wid } = useParams<{ wid: string }>();
  const pathname = usePathname();
  const [collapsed, toggleCollapsed] = useSidebarCollapsed();
  const { data: workspace, error } = useGetWorkspace(wid);
  const loadedId = workspace?.id;

  useEffect(() => {
    if (loadedId) rememberWorkspace(loadedId);
  }, [loadedId]);

  if (error) {
    const notFound = error instanceof ApiError && error.status === 404;
    return (
      <main className="flex flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
        <h1 className="text-2xl font-semibold">{notFound ? "Workspace not found" : "Couldn’t load this workspace"}</h1>
        <p className="text-base text-muted-foreground">
          {notFound ? "It was deleted or you’re no longer a member" : errorMessage(error)}
        </p>
        <Button variant="outline" render={<Link href="/w" />} nativeButton={false}>
          Go to home
        </Button>
      </main>
    );
  }

  if (!workspace) return <WorkspaceShellSkeleton />;

  return (
    <WorkspaceProvider workspace={workspace}>
      <div className="flex flex-1">
        <aside
          className={cn(
            "sticky top-0 hidden h-dvh shrink-0 overflow-hidden border-r border-sidebar-border bg-sidebar transition-[width] duration-300 ease-in-out motion-reduce:transition-none lg:block",
            collapsed ? "w-16" : "w-60",
          )}
        >
          <Sidebar collapsed={collapsed} onToggle={toggleCollapsed} />
        </aside>
        <div className="flex min-w-0 flex-1 flex-col">
          <TopBar pathname={pathname} />
          <main className="w-full flex-1 px-4 py-5 sm:py-8 md:px-8">{children}</main>
        </div>
      </div>
    </WorkspaceProvider>
  );
}

export function WorkspaceShellSkeleton() {
  const [collapsed] = useSidebarCollapsed();

  return (
    <div className="flex flex-1">
      <div
        className={cn(
          "hidden h-dvh shrink-0 border-r border-sidebar-border bg-sidebar lg:block",
          collapsed ? "w-16" : "w-60",
        )}
      >
        <div className="h-16 border-b border-sidebar-border" />
      </div>
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="h-14 border-b bg-card lg:h-16" />
        <div className="w-full px-4 py-5 sm:py-8 md:px-8">
          <Skeleton className="h-11 w-48" />
        </div>
      </div>
    </div>
  );
}
