"use client";

import { Building2Icon, CheckIcon, ChevronsUpDownIcon, PlusIcon } from "lucide-react";
import { useState } from "react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { cn } from "@/lib/utils";
import { CreateWorkspaceDialog } from "./CreateWorkspaceDialog";
import { useWorkspace } from "./WorkspaceProvider";

export function WorkspaceSwitcher({ collapsed = false }: { collapsed?: boolean }) {
  const { t } = useI18n();
  const { workspace } = useWorkspace();
  const { data: workspaces = [] } = useListWorkspaces();
  const router = useRouter();
  const [creating, setCreating] = useState(false);

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger
          aria-label={collapsed ? t.workspace.current(workspace.name) : undefined}
          title={collapsed ? workspace.name : undefined}
          className={cn(
            "cursor-pointer flex w-full items-center gap-2.5 overflow-hidden rounded-lg border text-left outline-none transition-[padding,border-color,background-color] duration-300 hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 data-popup-open:bg-muted motion-reduce:transition-none",
            collapsed ? "border-transparent p-[3px]" : "p-2",
          )}
        >
          <span
            aria-hidden
            className="flex size-8 shrink-0 items-center justify-center rounded-md bg-secondary text-secondary-foreground"
          >
            <Building2Icon className="size-4.5" />
          </span>
          <span
            className={cn(
              "flex min-w-0 flex-1 items-center gap-2 overflow-hidden transition-opacity duration-200 motion-reduce:transition-none",
              collapsed && "opacity-0",
            )}
          >
            <span className="min-w-0 flex-1">
              <span className="block truncate text-sm font-semibold">{workspace.name}</span>
              <span className="block truncate text-xs text-muted-foreground">{t.roles.label[workspace.role]}</span>
            </span>
            <ChevronsUpDownIcon className="size-4 shrink-0 text-muted-foreground" />
          </span>
        </DropdownMenuTrigger>
        <DropdownMenuContent side="top" align="start">
          <DropdownMenuGroup>
            <DropdownMenuLabel>{t.workspace.list}</DropdownMenuLabel>
            {workspaces.map((w) => (
              <DropdownMenuItem key={w.id} onClick={() => router.push(`/w/${w.id}`)}>
                <span className="flex-1 truncate">{w.name}</span>
                <span className="text-xs text-muted-foreground">{t.roles.label[w.role]}</span>
                {w.id === workspace.id && <CheckIcon className="size-4" />}
              </DropdownMenuItem>
            ))}
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={() => setCreating(true)}>
            <PlusIcon />
            {t.workspace.new}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <CreateWorkspaceDialog open={creating} onOpenChange={setCreating} />
    </>
  );
}
