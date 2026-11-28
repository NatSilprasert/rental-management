"use client";

import { ShieldCheckIcon } from "lucide-react";
import type { InvitationPreviewRole } from "@/lib/api/generated/model";
import { useI18n } from "@/i18n/I18nProvider";

/** What the invitee will be able to do. */
export function RoleSummary({ role }: { role: InvitationPreviewRole }) {
  const { t } = useI18n();

  return (
    <div className="flex items-center gap-3 rounded-xl border bg-card p-4 text-left">
      <span aria-hidden className="flex size-10 shrink-0 items-center justify-center rounded-md bg-secondary text-secondary-foreground">
        <ShieldCheckIcon className="size-5" />
      </span>
      <div className="min-w-0">
        <p className="text-base font-semibold">{t.invite.joinAs(t.roles.label[role])}</p>
        <p className="text-sm text-muted-foreground">{t.roles.description[role]}</p>
      </div>
    </div>
  );
}
