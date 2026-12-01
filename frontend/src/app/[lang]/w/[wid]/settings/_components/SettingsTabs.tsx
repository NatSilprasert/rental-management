"use client";

import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { cn } from "@/lib/utils";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, usePathname } from "@/i18n/navigation";

export function SettingsTabs() {
  const { t } = useI18n();
  const { workspace } = useWorkspace();
  const pathname = usePathname();
  const base = `/w/${workspace.id}/settings`;
  const tabs = [
    { href: `${base}/members`, label: t.settings.members },
    { href: `${base}/general`, label: t.settings.general },
  ];

  return (
    <div className="flex gap-5 border-b text-base font-semibold">
      {tabs.map((tab) => (
        <Link
          key={tab.href}
          href={tab.href}
          className={cn(
            "-mb-px border-b-2 border-transparent pb-2 text-muted-foreground hover:text-foreground",
            pathname === tab.href && "border-primary text-primary hover:text-primary",
          )}
        >
          {tab.label}
        </Link>
      ))}
    </div>
  );
}
