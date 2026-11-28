"use client";

import { useParams } from "next/navigation";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { rememberWorkspace } from "@/features/workspace/lastWorkspace";
import { WorkspaceProvider } from "@/features/workspace/WorkspaceProvider";
import { ApiError } from "@/lib/api/fetcher";
import { useGetWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, usePathname } from "@/i18n/navigation";
import { Sidebar } from "./Sidebar";
import { useSidebarCollapsed } from "./sidebarState";
import { TopBar } from "./TopBar";

export function WorkspaceShell({ children }: { children: React.ReactNode }) {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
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
        <h1 className="text-2xl font-semibold">{notFound ? t.workspace.notFound : t.workspace.loadFailed}</h1>
        <p className="text-base text-muted-foreground">
          {notFound ? t.workspace.notFoundText : errorMessage(error)}
        </p>
        <Button variant="outline" render={<Link href="/w" />} nativeButton={false}>
          {t.common.goHome}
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
          <main className="w-full flex-1 px-4 py-4 sm:py-6 md:px-8">{children}</main>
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
        <div className="w-full px-4 py-4 sm:py-5 md:px-8">
          <Skeleton className="h-11 w-48" />
        </div>
      </div>
    </div>
  );
}
