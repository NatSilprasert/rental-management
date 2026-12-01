import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useRouter } from "@/i18n/navigation";
import { getListWorkspacesQueryKey, useCreateWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";

/** State and submit logic for creating a workspace, then opening it. */
export function useCreateWorkspaceForm({ onCreated }: { onCreated?: () => void } = {}) {
  const [name, setName] = useState("");
  const router = useRouter();
  const errorMessage = useErrorMessage();
  const toast = useToast();
  const queryClient = useQueryClient();
  const create = useCreateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        onCreated?.();
        setName("");
        router.push(`/w/${ws.id}`);
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  return {
    name,
    setName,
    isPending: create.isPending,
    canSubmit: !create.isPending && !!name.trim(),
    onSubmit: (e: React.FormEvent) => {
      e.preventDefault();
      create.mutate({ data: { name } });
    },
  };
}
