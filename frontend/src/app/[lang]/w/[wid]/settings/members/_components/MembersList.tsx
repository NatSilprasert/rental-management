"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import { LogOutIcon, UserMinusIcon } from "lucide-react";
import { Skeleton } from "@/components/ui/skeleton";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useGetMe } from "@/lib/api/generated/auth/auth";
import {
  getListMembersQueryKey,
  useListMembers,
  useRemoveMember,
  useUpdateMember,
} from "@/lib/api/generated/members/members";
import type { Member } from "@/lib/api/generated/model";
import { getListWorkspacesQueryKey } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { outranks } from "@/lib/roles";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";
import { useToast } from "@/lib/useToast";
import { InvitationRows } from "./InvitationRows";
import { MemberListItem } from "./MemberListItem";
import { RoleSubMenu } from "./RoleSubMenu";
import { RowMenu } from "./RowMenu";

export function MembersList() {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const { data: me } = useGetMe();
  const { data: members, isPending, error } = useListMembers(workspace.id);
  const queryClient = useQueryClient();
  const router = useRouter();
  const [removing, setRemoving] = useState<Member | null>(null);

  const refresh = () => queryClient.invalidateQueries({ queryKey: getListMembersQueryKey(workspace.id) });

  const updateRole = useUpdateMember({
    mutation: {
      onSuccess: (m) => {
        toast.success(t.members.roleChanged(m.user.name || m.user.email, t.roles.label[m.role]));
        refresh();
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  const remove = useRemoveMember({
    mutation: {
      onSuccess: (_, vars) => {
        setRemoving(null);
        if (vars.uid === me?.id) {
          queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
          toast.success(t.members.left(workspace.name));
          router.push("/w");
          return;
        }
        toast.success(t.members.removed);
        refresh();
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  if (error) return <p className="text-sm text-destructive">{errorMessage(error)}</p>;
  if (isPending || !members) return <Skeleton className="h-32 rounded-xl" />;

  const canManage = can("members:manage");
  const isSelf = removing?.user.id === me?.id;

  return (
    <>
      <div className="rounded-xl border bg-card px-4 sm:px-5">
        <ul className="divide-y">
          {members.map((m) => {
            const self = m.user.id === me?.id;
            const manageable = canManage && !self && m.role !== "owner" && outranks(workspace.role, m.role);
            const name = m.user.name || m.user.email;
            return (
              <MemberListItem
                key={m.user.id}
                name={name}
                email={m.user.email}
                avatarUrl={m.user.avatarUrl}
                badges={
                  <>
                    <Badge variant={m.role === "owner" ? "owner" : "muted"}>{t.roles.label[m.role]}</Badge>
                    {self && <span className="text-sm text-muted-foreground">{t.members.you}</span>}
                  </>
                }
                actions={
                  <RowMenu name={name} email={m.user.email}>
                    {manageable && (
                      <RoleSubMenu
                        value={m.role}
                        disabled={updateRole.isPending}
                        onChange={(role) => updateRole.mutate({ wid: workspace.id, uid: m.user.id, data: { role } })}
                      />
                    )}
                    {(manageable || (self && m.role !== "owner")) && (
                      <>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem variant="destructive" onClick={() => setRemoving(m)}>
                          {self ? <LogOutIcon /> : <UserMinusIcon />}
                          {self ? t.members.leaveWorkspace : t.members.removeFromWorkspace}
                        </DropdownMenuItem>
                      </>
                    )}
                  </RowMenu>
                }
              />
            );
          })}
          {canManage && <InvitationRows />}
        </ul>
      </div>

      <AlertDialog open={!!removing} onOpenChange={(open) => !open && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{isSelf ? t.members.leaveTitle(workspace.name) : t.members.removeTitle}</AlertDialogTitle>
            <AlertDialogDescription>
              {isSelf
                ? t.members.leaveText
                : t.members.removeText(removing?.user.name || removing?.user.email || "")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={remove.isPending}
              onClick={() => removing && remove.mutate({ wid: workspace.id, uid: removing.user.id })}
            >
              {isSelf ? t.members.leave : t.members.remove}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
