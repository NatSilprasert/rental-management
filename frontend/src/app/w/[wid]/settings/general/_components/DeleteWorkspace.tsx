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
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { getListWorkspacesQueryKey, useDeleteWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { SettingRow } from "./SettingRow";

export function DeleteWorkspace() {
  const { workspace } = useWorkspace();
  const [confirm, setConfirm] = useState("");
  const queryClient = useQueryClient();
  const router = useRouter();
  const remove = useDeleteWorkspace({
    mutation: {
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        toast.success(`${workspace.name} deleted`);
        router.push("/w");
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  return (
    <div className="rounded-xl border border-destructive/30 bg-card px-6 sm:px-8">
      <SettingRow
        title="Delete workspace"
        description="Everyone loses access, and its properties, rooms and chatbot stop working."
      >
        <div className="flex sm:justify-end">
          <AlertDialog onOpenChange={() => setConfirm("")}>
            <AlertDialogTrigger render={<Button variant="destructive" />}>Delete workspace</AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete {workspace.name}?</AlertDialogTitle>
                <AlertDialogDescription>Type the workspace name to confirm.</AlertDialogDescription>
              </AlertDialogHeader>
              <Input
                aria-label="Workspace name"
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                placeholder={workspace.name}
              />
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction
                  variant="destructive"
                  disabled={confirm !== workspace.name || remove.isPending}
                  onClick={() => remove.mutate({ wid: workspace.id })}
                >
                  Delete
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </div>
      </SettingRow>
    </div>
  );
}
