import { ShieldCheckIcon } from "lucide-react";
import type { InvitationPreviewRole } from "@/lib/api/generated/model";
import { ROLE_DESCRIPTION, ROLE_LABEL } from "@/lib/roles";

/** What the invitee will be able to do. */
export function RoleSummary({ role }: { role: InvitationPreviewRole }) {
  return (
    <div className="flex items-center gap-3 rounded-xl border bg-card p-4 text-left">
      <span aria-hidden className="flex size-10 shrink-0 items-center justify-center rounded-md bg-secondary text-secondary-foreground">
        <ShieldCheckIcon className="size-5" />
      </span>
      <div className="min-w-0">
        <p className="text-base font-semibold">You’ll join as {ROLE_LABEL[role]}</p>
        <p className="text-sm text-muted-foreground">{ROLE_DESCRIPTION[role]}</p>
      </div>
    </div>
  );
}
