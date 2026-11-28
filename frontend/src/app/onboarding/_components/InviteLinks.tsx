"use client";

import { CopyIcon } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import type { CreatedInvitation } from "@/lib/api/generated/model";
import { ROLE_LABEL } from "@/lib/roles";

/** Links just created. The server only returns each one once. */
export function InviteLinks({ invitations }: { invitations: CreatedInvitation[] }) {
  const copy = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      toast.success("Link copied");
    } catch {
      toast.error("Couldn’t copy the link");
    }
  };

  return (
    <div className="flex flex-col gap-2">
      <ul className="divide-y rounded-md border px-3">
        {invitations.map((inv) => (
          <li key={inv.id} className="flex items-center gap-3 py-2">
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold">{inv.email}</p>
              <p className="text-xs text-muted-foreground">{ROLE_LABEL[inv.role]}</p>
            </div>
            <Button type="button" variant="outline" size="sm" onClick={() => copy(inv.inviteUrl)}>
              <CopyIcon />
              Copy link
            </Button>
          </li>
        ))}
      </ul>
      <p className="text-sm text-muted-foreground">Copy them now, they won’t be shown again</p>
    </div>
  );
}
