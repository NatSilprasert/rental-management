"use client";

import { useQueryClient } from "@tanstack/react-query";
import { CopyIcon } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import {
  getGetWorkspaceQueryKey,
  getListWorkspacesQueryKey,
  useUpdateWorkspace,
} from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { formatDate } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { useToast } from "@/lib/useToast";
import { SettingRow } from "./SettingRow";

export function WorkspaceDetails() {
  const { locale, t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const [name, setName] = useState(workspace.name);
  const queryClient = useQueryClient();
  const update = useUpdateWorkspace({
    mutation: {
      onSuccess: (ws) => {
        setName(ws.name); // the server trims it
        queryClient.setQueryData(getGetWorkspaceQueryKey(workspace.id), ws);
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        toast.success(t.general.renamed);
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
      toast.success(t.general.idCopied);
    } catch {
      toast.error(t.general.idCopyFailed);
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
      <div className="divide-y px-4 sm:px-5">
        <SettingRow title={t.general.name} description={t.general.nameHint} htmlFor="ws-name">
          <Input
            id="ws-name"
            required
            maxLength={100}
            value={name}
            disabled={!canEdit}
            onChange={(e) => setName(e.target.value)}
          />
        </SettingRow>
        <SettingRow title={t.general.id} description={t.general.idHint} htmlFor="ws-id">
          <div className="flex gap-2">
            <Input
              id="ws-id"
              readOnly
              value={workspace.id}
              onFocus={(e) => e.currentTarget.select()}
              className="font-mono sm:text-sm"
            />
            <Button type="button" variant="outline" size="icon-lg" onClick={copyId} aria-label={t.general.copyId}>
              <CopyIcon />
            </Button>
          </div>
        </SettingRow>
        <SettingRow title={t.general.role} description={t.roles.description[workspace.role]}>
          <Badge variant={workspace.role === "owner" ? "owner" : "muted"}>{t.roles.label[workspace.role]}</Badge>
        </SettingRow>
        <SettingRow title={t.general.created} description={t.general.createdHint}>
          <p className="text-base">{formatDate(locale, workspace.createdAt)}</p>
        </SettingRow>
      </div>

      <div className="flex min-h-14 flex-wrap items-center justify-end gap-2 border-t bg-muted/50 px-4 py-2 sm:px-5">
        {canEdit ? (
          <>
            {changed && (
              <Button type="button" variant="ghost" onClick={() => setName(workspace.name)}>
                {t.common.cancel}
              </Button>
            )}
            <Button type="submit" disabled={!canSave}>
              {update.isPending ? t.general.saving : t.general.save}
            </Button>
          </>
        ) : (
          <p className="mr-auto text-sm text-muted-foreground">{t.general.renameNotAllowed}</p>
        )}
      </div>
    </form>
  );
}
