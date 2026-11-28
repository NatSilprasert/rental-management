"use client";

import { useQueryClient } from "@tanstack/react-query";
import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { DropdownMenuItem, DropdownMenuSeparator } from "@/components/ui/dropdown-menu";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getListInvitationsQueryKey,
  useListInvitations,
  useRevokeInvitation,
  useUpdateInvitation,
} from "@/lib/api/generated/invitations/invitations";
import { errorMessage } from "@/lib/errors";
import { outranks, ROLE_LABEL } from "@/lib/roles";
import { MemberListItem } from "./MemberListItem";
import { RoleSubMenu } from "./RoleSubMenu";
import { RowMenu } from "./RowMenu";

/** Unaccepted invitations, listed after the members. Renders `<li>`s. */
export function InvitationRows() {
  const { workspace } = useWorkspace();
  const { data: invitations, error } = useListInvitations(workspace.id);
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: getListInvitationsQueryKey(workspace.id) });
  const updateRole = useUpdateInvitation({
    mutation: {
      onSuccess: (inv) => {
        toast.success(`${inv.email} is now invited as ${ROLE_LABEL[inv.role].toLowerCase()}`);
        refresh();
      },
      onError: (e) => {
        toast.error(errorMessage(e));
        refresh(); // it may have been accepted or revoked meanwhile
      },
    },
  });
  const revoke = useRevokeInvitation({
    mutation: {
      onSuccess: () => {
        toast.success("Invitation revoked");
        refresh();
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  if (error) return <li className="py-4 text-sm text-destructive">{errorMessage(error)}</li>;

  return invitations?.map((inv) => {
    // An invitee has no profile yet, so the part before "@" stands in for a name.
    const name = inv.email.split("@")[0];
    return (
      <MemberListItem
        key={inv.id}
        name={name}
        email={inv.email}
        badges={
          <>
            <Badge variant="muted">{ROLE_LABEL[inv.role]}</Badge>
            <Badge variant="warning">
              <span className="sm:hidden">Pending</span>
              <span className="max-sm:hidden">Invitation pending</span>
            </Badge>
          </>
        }
        actions={
          <RowMenu name={name} email={inv.email}>
            {outranks(workspace.role, inv.role) && (
              <RoleSubMenu
                value={inv.role}
                disabled={updateRole.isPending}
                onChange={(role) => updateRole.mutate({ wid: workspace.id, iid: inv.id, data: { role } })}
              />
            )}
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              disabled={revoke.isPending}
              onClick={() => revoke.mutate({ wid: workspace.id, iid: inv.id })}
            >
              <Trash2Icon />
              Revoke invitation
            </DropdownMenuItem>
          </RowMenu>
        }
      />
    );
  });
}
