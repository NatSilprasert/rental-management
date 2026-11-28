"use client";

import { CopyIcon } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import type { OnboardingLink } from "@/lib/api/generated/model";
import { ROLE_LABEL } from "@/lib/roles";

/** Links just created. The server only returns each one once. */
export function InviteLinks({ links }: { links: OnboardingLink[] }) {
  const copy = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      toast.success("Link copied");
    } catch {
      toast.error("Couldn’t copy the link");
    }
  };

  return (
    <ul className="w-full divide-y rounded-xl border bg-card px-4">
      {links.map((link) => (
        <li key={link.email} className="flex items-center gap-3 py-3">
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-semibold">{link.email}</p>
            <p className="text-xs text-muted-foreground">{ROLE_LABEL[link.role]}</p>
          </div>
          <Button type="button" variant="outline" size="sm" onClick={() => copy(link.inviteUrl)}>
            <CopyIcon />
            Copy link
          </Button>
        </li>
      ))}
    </ul>
  );
}
