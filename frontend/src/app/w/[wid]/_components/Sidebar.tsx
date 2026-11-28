"use client";

import { PanelLeftCloseIcon, PanelLeftOpenIcon } from "lucide-react";
import { Brand } from "@/components/Brand";
import { Button } from "@/components/ui/button";
import { WorkspaceSwitcher } from "@/features/workspace/WorkspaceSwitcher";
import { cn } from "@/lib/utils";
import { WorkspaceNav } from "./WorkspaceNav";

type Props = {
  collapsed?: boolean;
  /** Shows the collapse button when given. */
  onToggle?: () => void;
  onNavigate?: () => void;
};

/** Wordmark on top, navigation in the middle, current workspace at the bottom. */
export function Sidebar({ collapsed = false, onToggle, onNavigate }: Props) {
  const ToggleIcon = collapsed ? PanelLeftOpenIcon : PanelLeftCloseIcon;

  return (
    <div className="flex h-full flex-col">
      <div className="flex h-14 shrink-0 items-center border-b border-sidebar-border px-3.5 lg:h-16">
        {/* Stays mounted so it can fade; `inert` takes it out of the tab order. */}
        <div
          inert={collapsed}
          className={cn(
            "min-w-0 flex-1 overflow-hidden transition-opacity duration-200 motion-reduce:transition-none",
            collapsed && "opacity-0",
          )}
        >
          <Brand className="ml-2 text-xl" />
        </div>
        {onToggle && (
          <Button
            variant="ghost"
            size="icon-sm"
            className="shrink-0 text-muted-foreground hover:text-muted-foreground cursor-pointer"
            onClick={onToggle}
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          >
            <ToggleIcon className="size-4.5" />
          </Button>
        )}
      </div>
      <WorkspaceNav collapsed={collapsed} onNavigate={onNavigate} />
      <div className="shrink-0 border-t border-sidebar-border p-3">
        <WorkspaceSwitcher collapsed={collapsed} />
      </div>
    </div>
  );
}
