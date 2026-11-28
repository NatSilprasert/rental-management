"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { useCreateWorkspaceForm } from "@/features/workspace/useCreateWorkspaceForm";
import { WorkspaceNameField } from "@/features/workspace/WorkspaceNameField";
import type { MyWorkspace } from "@/lib/api/generated/model";
import {
  getGetWorkspaceQueryKey,
  getListWorkspacesQueryKey,
  useUpdateWorkspace,
} from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { StepLayout } from "./StepLayout";
import { stepUrl } from "./steps";

/** First visit: no workspace yet. */
export function CreateWorkspaceStep() {
  const form = useCreateWorkspaceForm({ destination: (id) => stepUrl(id, "invite") });

  return (
    <StepLayout
      title="Create your workspace"
      description="One workspace per business, such as a hotel"
      onSubmit={form.submit}
      submitLabel={form.isPending ? "Creating…" : "Next"}
      submitDisabled={!form.name.trim()}
      busy={form.isPending}
    >
      <WorkspaceNameField value={form.name} onChange={form.setName} />
    </StepLayout>
  );
}

/** Reached with Back: the workspace exists, so this renames it. */
export function RenameWorkspaceStep({ workspace }: { workspace: MyWorkspace }) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const [name, setName] = useState(workspace.name);
  const next = () => router.replace(stepUrl(workspace.id, "invite"));
  const update = useUpdateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        queryClient.setQueryData(getGetWorkspaceQueryKey(workspace.id), ws);
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        next();
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });
  const canEdit = workspace.permissions.includes("workspace:update");

  return (
    <StepLayout
      title="Name your workspace"
      description="You can change this later in settings"
      onSubmit={() => {
        if (!canEdit || name.trim() === workspace.name) next();
        else update.mutate({ wid: workspace.id, data: { name } });
      }}
      submitLabel={update.isPending ? "Saving…" : "Next"}
      submitDisabled={!name.trim()}
      busy={update.isPending}
    >
      <WorkspaceNameField value={name} onChange={setName} />
    </StepLayout>
  );
}
