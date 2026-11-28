"use client";

import { useState } from "react";
import { UserPlusIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { InviteDialog } from "./_components/InviteDialog";
import { MembersList } from "./_components/MembersList";

export default function MembersPage() {
  const { can } = useWorkspace();
  const [inviting, setInviting] = useState(false);
  const canManage = can("members:manage");

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <section className="flex flex-col gap-3 sm:gap-5">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h2 className="text-xl font-semibold">Members</h2>
            <p className="flex text-base text-muted-foreground">
              Add members to <span className="hidden md:flex">collaborate within a </span> workspace
            </p>
          </div>
          {canManage && (
            <Button onClick={() => setInviting(true)}>
              <UserPlusIcon />
              Invite
            </Button>
          )}
        </div>
        <MembersList />
      </section>

      {canManage && <InviteDialog open={inviting} onOpenChange={setInviting} />}
    </div>
  );
}
