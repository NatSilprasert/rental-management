"use client";

import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { cn } from "@/lib/utils";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, usePathname } from "@/i18n/navigation";
import { type NavItem, workspaceNav } from "./navigation";

type Props = { collapsed?: boolean; onNavigate?: () => void };

export function WorkspaceNav({ collapsed, onNavigate }: Props) {
  const { t } = useI18n();
  const { workspace } = useWorkspace();
  const { main, secondary } = workspaceNav(workspace.id, t.nav);

  return (
    <nav className="flex min-h-0 flex-1 flex-col justify-between gap-6 overflow-x-hidden overflow-y-auto px-3 py-4">
      {[main, secondary].map((items, i) => (
        <ul key={i} className="flex flex-col gap-1">
          {items.map((item) => (
            <li key={item.href}>
              <NavLink item={item} collapsed={collapsed} onNavigate={onNavigate} />
            </li>
          ))}
        </ul>
      ))}
    </nav>
  );
}

function NavLink({ item, collapsed, onNavigate }: Props & { item: NavItem }) {
  const { t } = useI18n();
  const pathname = usePathname();
  const { href, label, icon: Icon, soon, match } = item;
  // The padding keeps the icon in the same spot at both widths, so only the label moves.
  const classes = "relative flex h-10 items-center gap-3 rounded-lg px-[11px] text-sm";
  const content = (
    <>
      <Icon className="size-4.5 shrink-0" />
      <span
        className={cn(
          "flex min-w-0 flex-1 items-center justify-between gap-2 overflow-hidden whitespace-nowrap transition-opacity duration-200 motion-reduce:transition-none",
          collapsed && "opacity-0",
        )}
      >
        {label}
        {soon && <span className="rounded-sm bg-muted px-1.5 text-xs text-muted-foreground">{t.nav.soon}</span>}
      </span>
    </>
  );

  if (soon) {
    return (
      <span
        aria-disabled="true"
        title={t.nav.comingSoon(label)}
        className={cn(classes, "cursor-not-allowed text-muted-foreground/60")}
      >
        {content}
      </span>
    );
  }

  const active = match ? pathname.startsWith(match) : pathname === href;
  return (
    <Link
      href={href}
      onClick={onNavigate}
      aria-current={active ? "page" : undefined}
      title={collapsed ? label : undefined}
      className={cn(
        classes,
        "text-sidebar-foreground/80 transition-colors hover:bg-muted hover:text-sidebar-foreground",
        // The bar hugs the sidebar edge, outside the item's own background.
        active &&
          "bg-sidebar-accent text-sidebar-accent-foreground before:absolute before:inset-y-0 before:-left-3 before:w-1 before:rounded-r-full before:bg-sidebar-primary hover:bg-sidebar-accent hover:text-sidebar-accent-foreground",
      )}
    >
      {content}
    </Link>
  );
}
