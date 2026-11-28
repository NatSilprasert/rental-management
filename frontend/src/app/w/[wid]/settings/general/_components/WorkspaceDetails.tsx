"use client";

import { useQueryClient } from "@tanstack/react-query";
import { CopyIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getGetWorkspaceQueryKey,
  getListWorkspacesQueryKey,
  useUpdateWorkspace,
} from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { ROLE_DESCRIPTION, ROLE_LABEL } from "@/lib/roles";
import { SettingRow } from "./SettingRow";

export function WorkspaceDetails() {
  const { workspace, can } = useWorkspace();
  const [name, setName] = useState(workspace.name);
  const queryClient = useQueryClient();
  const update = useUpdateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        setName(ws.name); // the server trims it
        queryClient.setQueryData(getGetWorkspaceQueryKey(workspace.id), ws);
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        toast.success("Workspace renamed");
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  const canEdit = can("workspace:update");
  const changed = name !== workspace.name;
  const canSave = changed && !!name.trim() && !update.isPending;

  const copyId = async () => {
    try {
      await navigator.clipboard.writeText(workspace.id);
      toast.success("Workspace ID copied");
    } catch {
      toast.error("Couldn’t copy the ID");
    }
  };

  return (
    <form
      className="overflow-hidden rounded-xl border bg-card"
      onSubmit={(e) => {
        e.preventDefault();
        if (canSave) update.mutate({ wid: workspace.id, data: { name } });
      }}
    >
      <div className="divide-y px-4 sm:px-8">
        <SettingRow title="Workspace name" description="Shown to everyone in the workspace" htmlFor="ws-name">
          <Input
            id="ws-name"
            required
            maxLength={100}
            value={name}
            disabled={!canEdit}
            onChange={(e) => setName(e.target.value)}
          />
        </SettingRow>
        <SettingRow title="Workspace ID" description="Use this when you need support" htmlFor="ws-id">
          <div className="flex gap-2">
            <Input
              id="ws-id"
              readOnly
              value={workspace.id}
              onFocus={(e) => e.currentTarget.select()}
              className="font-mono sm:text-sm"
            />
            <Button type="button" variant="outline" size="icon-lg" onClick={copyId} aria-label="Copy workspace ID">
              <CopyIcon />
            </Button>
          </div>
        </SettingRow>
        <SettingRow
          title="Your role"
          description={
            workspace.role === "owner" ? "Full control, including deleting the workspace" : ROLE_DESCRIPTION[workspace.role]
          }
        >
          <Badge variant={workspace.role === "owner" ? "owner" : "muted"}>{ROLE_LABEL[workspace.role]}</Badge>
        </SettingRow>
        <SettingRow title="Created" description="When this workspace was set up">
          <p className="text-base">{new Date(workspace.createdAt).toLocaleDateString("th-TH", { dateStyle: "medium" })}</p>
        </SettingRow>
      </div>

      <div className="flex min-h-16 sm:min-h-18 flex-wrap items-center justify-end gap-2 border-t bg-muted/50 px-4 py-3 sm:px-8">
        {canEdit ? (
          <>
            {changed && (
              <Button type="button" variant="ghost" onClick={() => setName(workspace.name)}>
                Cancel
              </Button>
            )}
            <Button type="submit" disabled={!canSave}>
              {update.isPending ? "Saving…" : "Save changes"}
            </Button>
          </>
        ) : (
          <p className="mr-auto text-sm text-muted-foreground">Only owners and admins can rename the workspace</p>
        )}
      </div>
    </form>
  );
}
