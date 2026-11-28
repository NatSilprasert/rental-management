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
import { Label } from "@/components/ui/label";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getGetWorkspaceQueryKey,
  getListWorkspacesQueryKey,
  useDeleteWorkspace,
  useUpdateWorkspace,
} from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";

export default function GeneralSettingsPage() {
  const { workspace, can } = useWorkspace();
  const [name, setName] = useState(workspace.name);
  const [confirm, setConfirm] = useState("");
  const queryClient = useQueryClient();
  const router = useRouter();

  const update = useUpdateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        queryClient.setQueryData(getGetWorkspaceQueryKey(workspace.id), ws);
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        toast.success("Workspace renamed");
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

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

  const canEdit = can("workspace:update");

  return (
    <div className="flex max-w-xl flex-col gap-10">
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          update.mutate({ wid: workspace.id, data: { name } });
        }}
      >
        <Label htmlFor="ws-name">Workspace name</Label>
        <div className="flex gap-2">
          <Input
            id="ws-name"
            required
            maxLength={100}
            value={name}
            disabled={!canEdit}
            onChange={(e) => setName(e.target.value)}
          />
          {canEdit && (
            <Button type="submit" size="lg" disabled={update.isPending || !name.trim() || name === workspace.name}>
              Save
            </Button>
          )}
        </div>
        {!canEdit && <p className="text-sm text-muted-foreground">Only owners and admins can rename the workspace.</p>}
      </form>

      {can("workspace:delete") && (
        <section className="flex flex-col gap-3 rounded-3xl border-2 border-destructive/30 bg-card px-8 py-6">
          <div>
            <h2 className="text-xl font-semibold">Delete workspace</h2>
            <p className="text-base text-muted-foreground">
              Everyone loses access, and its properties, rooms and chatbot stop working.
            </p>
          </div>
          <AlertDialog onOpenChange={() => setConfirm("")}>
            <AlertDialogTrigger render={<Button variant="destructive" className="self-start" />}>
              Delete workspace
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete {workspace.name}?</AlertDialogTitle>
                <AlertDialogDescription>Type the workspace name to confirm.</AlertDialogDescription>
              </AlertDialogHeader>
              <Input value={confirm} onChange={(e) => setConfirm(e.target.value)} placeholder={workspace.name} />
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
        </section>
      )}
    </div>
  );
}
