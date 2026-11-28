"use client";

import { useState } from "react";
import { UserPlusIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { InviteDialog } from "./_components/InviteDialog";
import { MembersTable } from "./_components/MembersTable";
import { PendingInvitations } from "./_components/PendingInvitations";

export default function MembersPage() {
  const { can } = useWorkspace();
  const [inviting, setInviting] = useState(false);
  const canManage = can("members:manage");

  return (
    <div className="flex flex-col gap-8">
      <section className="flex flex-col gap-3">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-xl font-semibold">Members</h2>
            <p className="text-base text-muted-foreground">People who can access this workspace.</p>
          </div>
          {canManage && (
            <Button onClick={() => setInviting(true)}>
              <UserPlusIcon />
              Invite
            </Button>
          )}
        </div>
        <MembersTable />
      </section>

      {canManage && <PendingInvitations />}
      {canManage && <InviteDialog open={inviting} onOpenChange={setInviting} />}
    </div>
  );
}
