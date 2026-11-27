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
    <nav className="flex items-center gap-1 text-sm">
      {items.map((item) => {
        const active = item.match ? pathname.startsWith(item.match) : pathname === item.href;
        if (item.soon) {
          return (
            <span key={item.href} className="cursor-not-allowed px-3 py-1.5 text-muted-foreground/60" title="Coming soon">
              {item.label}
            </span>
          );
        }
        return (
          <Link
            key={item.href}
            href={item.href}
            className={cn(
              "rounded-md px-3 py-1.5 text-muted-foreground transition-colors hover:text-foreground",
              active && "bg-muted text-foreground",
            )}
          >
            {item.label}
          </Link>
        );
      })}
    </nav>
  );
}
