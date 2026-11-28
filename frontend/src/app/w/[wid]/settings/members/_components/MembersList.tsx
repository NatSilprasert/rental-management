"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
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
import { errorMessage } from "@/lib/errors";
import { outranks, ROLE_LABEL } from "@/lib/roles";
import { InvitationRows } from "./InvitationRows";
import { MemberListItem } from "./MemberListItem";
import { RoleSubMenu } from "./RoleSubMenu";
import { RowMenu } from "./RowMenu";

export function MembersList() {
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
        toast.success(`${m.user.name || m.user.email} is now ${ROLE_LABEL[m.role].toLowerCase()}`);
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
          toast.success(`You left ${workspace.name}`);
          router.push("/w");
          return;
        }
        toast.success("Member removed");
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
      <div className="rounded-xl border bg-card px-6 sm:px-8">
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
                    <Badge variant={m.role === "owner" ? "owner" : "muted"}>{ROLE_LABEL[m.role]}</Badge>
                    {self && <span className="text-sm text-muted-foreground">You</span>}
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
                          {self ? "Leave workspace" : "Remove from workspace"}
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
            <AlertDialogTitle>{isSelf ? `Leave ${workspace.name}?` : "Remove member?"}</AlertDialogTitle>
            <AlertDialogDescription>
              {isSelf
                ? "You'll lose access until someone invites you again."
                : `${removing?.user.name || removing?.user.email} will lose access to this workspace.`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={remove.isPending}
              onClick={() => removing && remove.mutate({ wid: workspace.id, uid: removing.user.id })}
            >
              {isSelf ? "Leave" : "Remove"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
