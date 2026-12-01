"use client";

import { UserMenu } from "@/features/auth/UserMenu";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { LanguageMenu } from "@/i18n/LanguageMenu";
import { MobileSidebar } from "./MobileSidebar";
import { NotificationsMenu } from "./NotificationsMenu";
import { QuickSearch } from "./QuickSearch";

export function TopBar({ pathname }: { pathname: string }) {
  const { workspace } = useWorkspace();

  return (
    <header className="sticky top-0 z-40 h-14 shrink-0 border-b bg-card lg:h-16">
      <div className="flex h-full w-full items-center gap-3 px-4 md:px-6">
        <div className="flex min-w-0 items-center gap-2 lg:hidden">
          {/* Remounting on navigation closes the drawer. */}
          <MobileSidebar key={pathname} />
          <span className="truncate text-sm font-semibold sm:hidden">{workspace.name}</span>
        </div>
        <div className="ml-auto flex shrink-0 items-center gap-2 sm:ml-0 sm:flex-1">
          <QuickSearch />
          <div className="ml-auto flex items-center gap-2 md:gap-3">
            <LanguageMenu variant="outline" compact />
            <NotificationsMenu />
            <UserMenu />
          </div>
        </div>
      </div>
    </header>
  );
}
