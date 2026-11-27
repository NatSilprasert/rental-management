"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { cn } from "@/lib/utils";

export function SettingsTabs() {
  const { workspace } = useWorkspace();
  const pathname = usePathname();
  const base = `/w/${workspace.id}/settings`;
  const tabs = [
    { href: `${base}/members`, label: "Members" },
    { href: `${base}/general`, label: "General" },
  ];

  return (
    <div className="flex gap-4 border-b text-sm">
      {tabs.map((t) => (
        <Link
          key={t.href}
          href={t.href}
          className={cn(
            "-mb-px border-b-2 border-transparent pb-2 text-muted-foreground hover:text-foreground",
            pathname === t.href && "border-foreground text-foreground",
          )}
        >
          {t.label}
        </Link>
      ))}
    </div>
  );
}
