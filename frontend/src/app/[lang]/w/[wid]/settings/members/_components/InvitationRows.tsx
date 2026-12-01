"use client";

import { useQueryClient } from "@tanstack/react-query";
import { Trash2Icon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { DropdownMenuItem, DropdownMenuSeparator } from "@/components/ui/dropdown-menu";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getListInvitationsQueryKey,
  useListInvitations,
  useRevokeInvitation,
  useUpdateInvitation,
} from "@/lib/api/generated/invitations/invitations";
import { useErrorMessage } from "@/lib/errors";
import { outranks } from "@/lib/roles";
import { useI18n } from "@/i18n/I18nProvider";
import { useToast } from "@/lib/useToast";
import { MemberListItem } from "./MemberListItem";
import { RoleSubMenu } from "./RoleSubMenu";
import { RowMenu } from "./RowMenu";

/** Unaccepted invitations, listed after the members. Renders `<li>`s. */
export function InvitationRows() {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const { data: invitations, error } = useListInvitations(workspace.id);
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: getListInvitationsQueryKey(workspace.id) });
  const updateRole = useUpdateInvitation({
    mutation: {
      onSuccess: (inv) => {
        toast.success(t.members.invitationRoleChanged(inv.email, t.roles.label[inv.role]));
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
        toast.success(t.members.revoked);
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
            <Badge variant="muted">{t.roles.label[inv.role]}</Badge>
            <Badge variant="warning">
              <span className="sm:hidden">{t.members.pending}</span>
              <span className="max-sm:hidden">{t.members.invitationPending}</span>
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
              {t.members.revoke}
            </DropdownMenuItem>
          </RowMenu>
        }
      />
    );
  });
}
