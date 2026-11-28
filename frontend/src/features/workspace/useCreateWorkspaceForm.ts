import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { getListWorkspacesQueryKey, useCreateWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";

/** State and submit logic for creating a workspace, then opening it. */
export function useCreateWorkspaceForm({ onCreated }: { onCreated?: () => void } = {}) {
  const [name, setName] = useState("");
  const router = useRouter();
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
