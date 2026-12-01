"use client";

import { CopyIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { OnboardingLink } from "@/lib/api/generated/model";
import { useI18n } from "@/i18n/I18nProvider";
import { useToast } from "@/lib/useToast";

/** Links just created. The server only returns each one once. */
export function InviteLinks({ links }: { links: OnboardingLink[] }) {
  const { t } = useI18n();
  const toast = useToast();
  const copy = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      toast.success(t.common.linkCopied);
    } catch {
      toast.error(t.common.linkCopyFailed);
    }
  };

  return (
    <ul className="w-full divide-y rounded-xl border bg-card px-4">
      {links.map((link) => (
        <li key={link.email} className="flex items-center gap-3 py-3">
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-semibold">{link.email}</p>
            <p className="text-xs text-muted-foreground">{t.roles.label[link.role]}</p>
          </div>
          <Button type="button" variant="outline" size="sm" onClick={() => copy(link.inviteUrl)}>
            <CopyIcon />
            {t.common.copyLink}
          </Button>
        </li>
      ))}
    </ul>
  );
}
