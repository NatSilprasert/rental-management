import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { getListWorkspacesQueryKey, useCreateWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";

/** State and submit logic for creating a workspace, then moving on to it. */
export function useCreateWorkspaceForm({
  onCreated,
  destination = (id) => `/w/${id}`,
}: { onCreated?: () => void; destination?: (workspaceId: string) => string } = {}) {
  const [name, setName] = useState("");
  const router = useRouter();
  const queryClient = useQueryClient();
  const create = useCreateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        onCreated?.();
        setName("");
        router.push(destination(ws.id));
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  return {
    name,
    setName,
    isPending: create.isPending,
    canSubmit: !create.isPending && !!name.trim(),
    submit: () => create.mutate({ data: { name } }),
    onSubmit: (e: React.FormEvent) => {
      e.preventDefault();
      create.mutate({ data: { name } });
    },
  };
}
