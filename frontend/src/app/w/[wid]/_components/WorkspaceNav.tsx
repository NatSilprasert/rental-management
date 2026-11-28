"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { cn } from "@/lib/utils";

type NavItem = { href: string; label: string; soon?: boolean; match?: string };

export function WorkspaceNav() {
  const { workspace } = useWorkspace();
  const pathname = usePathname();
  const base = `/w/${workspace.id}`;

  const items: NavItem[] = [
    { href: base, label: "Overview" },
    { href: `${base}/properties`, label: "Properties", soon: true },
    { href: `${base}/chatbot`, label: "Chatbot", soon: true },
    { href: `${base}/settings/members`, label: "Settings", match: `${base}/settings` },
  ];

  return (
    <nav className="flex min-w-0 items-center gap-1 overflow-x-auto text-sm font-semibold">
      {items.map((item) => {
        const active = item.match ? pathname.startsWith(item.match) : pathname === item.href;
        if (item.soon) {
          return (
            <span key={item.href} className="cursor-not-allowed px-4 py-2 text-muted-foreground/60 lg:px-5" title="Coming soon">
              {item.label}
            </span>
          );
        }
        return (
          <Link
            key={item.href}
            href={item.href}
            className={cn(
              "rounded-full px-4 py-2 text-muted-foreground lg:px-5 transition-colors hover:text-foreground",
              active && "bg-secondary text-secondary-foreground hover:text-secondary-foreground",
            )}
          >
            {item.label}
          </Link>
        );
      })}
    </nav>
  );
}
