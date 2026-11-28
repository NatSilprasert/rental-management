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
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { initials } from "@/features/auth/UserMenu";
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
import { assignableRoles, outranks, ROLE_LABEL } from "@/lib/roles";
import { RoleSelect } from "./RoleSelect";

export function MembersTable() {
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
  if (isPending || !members) return <Skeleton className="h-32 rounded-3xl" />;

  const canManage = can("members:manage");
  const options = assignableRoles(workspace.role);
  const isSelf = removing?.user.id === me?.id;

  return (
    <>
      <ul className="divide-y rounded-3xl border-2 bg-card">
        {members.map((m) => {
          const self = m.user.id === me?.id;
          const manageable = canManage && !self && m.role !== "owner" && outranks(workspace.role, m.role);
          return (
            <li key={m.user.id} className="flex items-center gap-3 px-6 py-4 sm:px-8">
              <Avatar>
                <AvatarImage src={m.user.avatarUrl || undefined} alt="" />
                <AvatarFallback>{initials(m.user.name || m.user.email)}</AvatarFallback>
              </Avatar>
              <div className="min-w-0 flex-1">
                <p className="truncate text-base font-semibold">
                  {m.user.name || m.user.email}
                  {self && <span className="font-medium text-muted-foreground"> (you)</span>}
                </p>
                <p className="truncate text-sm text-muted-foreground">{m.user.email}</p>
              </div>

              {manageable ? (
                <RoleSelect
                  className="w-36"
                  size="sm"
                  value={m.role as Exclude<typeof m.role, "owner">}
                  options={options}
                  disabled={updateRole.isPending}
                  onChange={(role) => updateRole.mutate({ wid: workspace.id, uid: m.user.id, data: { role } })}
                />
              ) : (
                <Badge variant={m.role === "owner" ? "default" : "secondary"}>{ROLE_LABEL[m.role]}</Badge>
              )}

              {(manageable || (self && m.role !== "owner")) && (
                <Button variant="ghost" size="sm" onClick={() => setRemoving(m)}>
                  {self ? "Leave" : "Remove"}
                </Button>
              )}
            </li>
          );
        })}
      </ul>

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
