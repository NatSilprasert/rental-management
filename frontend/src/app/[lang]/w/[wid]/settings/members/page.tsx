"use client";

import { useState } from "react";
import { UserPlusIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { InviteDialog } from "./_components/InviteDialog";
import { MembersList } from "./_components/MembersList";

export default function MembersPage() {
  const { t } = useI18n();
  const { can } = useWorkspace();
  const [inviting, setInviting] = useState(false);
  const canManage = can("members:manage");

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <section className="flex flex-col gap-3 sm:gap-5">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h2 className="text-xl font-semibold">{t.members.title}</h2>
            <p className="text-base text-muted-foreground">
              <span className="md:hidden">{t.members.subtitleShort}</span>
              <span className="max-md:hidden">{t.members.subtitle}</span>
            </p>
          </div>
          {canManage && (
            <Button onClick={() => setInviting(true)}>
              <UserPlusIcon />
              {t.members.invite}
            </Button>
          )}
        </div>
        <MembersList />
      </section>

      {canManage && <InviteDialog open={inviting} onOpenChange={setInviting} />}
    </div>
  );
}
