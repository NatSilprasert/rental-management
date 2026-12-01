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
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { getListWorkspacesQueryKey, useDeleteWorkspace } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";
import { useToast } from "@/lib/useToast";
import { SettingRow } from "./SettingRow";

export function DeleteWorkspace() {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const [confirm, setConfirm] = useState("");
  const queryClient = useQueryClient();
  const router = useRouter();
  const remove = useDeleteWorkspace({
    mutation: {
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        toast.success(t.general.deleted(workspace.name));
        router.push("/w");
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  return (
    <div className="rounded-xl border border-destructive/30 bg-card px-4 sm:px-5">
      <SettingRow
        title={t.general.delete}
        description={t.general.deleteHint}
      >
        <div className="flex sm:justify-end">
          <AlertDialog onOpenChange={() => setConfirm("")}>
            <AlertDialogTrigger render={<Button variant="destructive" />}>{t.general.delete}</AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t.general.deleteTitle(workspace.name)}</AlertDialogTitle>
                <AlertDialogDescription>{t.general.deleteConfirm}</AlertDialogDescription>
              </AlertDialogHeader>
              <Input
                aria-label={t.general.name}
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                placeholder={workspace.name}
              />
              <AlertDialogFooter>
                <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                <AlertDialogAction
                  variant="destructive"
                  disabled={confirm !== workspace.name || remove.isPending}
                  onClick={() => remove.mutate({ wid: workspace.id })}
                >
                  {t.general.deleteAction}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </div>
      </SettingRow>
    </div>
  );
}
