"use client";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useI18n } from "@/i18n/I18nProvider";
import { useCreateWorkspaceForm } from "./useCreateWorkspaceForm";
import { WorkspaceNameField } from "./WorkspaceNameField";

export function CreateWorkspaceDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const { t } = useI18n();
  const form = useCreateWorkspaceForm({ onCreated: () => onOpenChange(false) });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form className="flex flex-col gap-4" onSubmit={form.onSubmit}>
          <DialogHeader>
            <DialogTitle>{t.workspace.new}</DialogTitle>
            <DialogDescription>{t.workspace.hint}</DialogDescription>
          </DialogHeader>
          <WorkspaceNameField value={form.name} onChange={form.setName} />
          <DialogFooter>
            <Button type="submit" disabled={!form.canSubmit}>
              {form.isPending ? t.workspace.creating : t.workspace.create}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
