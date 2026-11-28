"use client";

import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getListInvitationsQueryKey,
  useListInvitations,
  useRevokeInvitation,
} from "@/lib/api/generated/invitations/invitations";
import { errorMessage } from "@/lib/errors";
import { ROLE_LABEL } from "@/lib/roles";

export function PendingInvitations() {
  const { workspace } = useWorkspace();
  const { data: invitations } = useListInvitations(workspace.id);
  const queryClient = useQueryClient();
  const revoke = useRevokeInvitation({
    mutation: {
      onSuccess: () => {
        toast.success("Invitation revoked");
        queryClient.invalidateQueries({ queryKey: getListInvitationsQueryKey(workspace.id) });
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  if (!invitations?.length) return null;

  return (
    <section className="flex flex-col gap-3">
      <div>
        <h2 className="text-xl font-semibold">Pending invitations</h2>
        <p className="text-base text-muted-foreground">Links that haven’t been accepted yet.</p>
      </div>
      <ul className="divide-y rounded-3xl border-2 bg-card">
        {invitations.map((inv) => (
          <li key={inv.id} className="flex items-center gap-3 px-6 py-4 sm:px-8">
            <div className="min-w-0 flex-1">
              <p className="truncate text-base font-semibold">{inv.email}</p>
              <p className="text-sm text-muted-foreground">
                Invited by {inv.invitedBy} · expires{" "}
                {new Date(inv.expiresAt).toLocaleDateString("th-TH", { dateStyle: "medium" })}
              </p>
            </div>
            <Badge variant="outline">{ROLE_LABEL[inv.role]}</Badge>
            <Button
              variant="ghost"
              size="sm"
              disabled={revoke.isPending}
              onClick={() => revoke.mutate({ wid: workspace.id, iid: inv.id })}
            >
              Revoke
            </Button>
          </li>
        ))}
      </ul>
    </section>
  );
}
