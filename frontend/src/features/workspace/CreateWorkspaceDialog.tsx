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
import { useCreateWorkspaceForm } from "./useCreateWorkspaceForm";
import { WorkspaceNameField } from "./WorkspaceNameField";

export function CreateWorkspaceDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const form = useCreateWorkspaceForm({ onCreated: () => onOpenChange(false) });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form className="flex flex-col gap-4" onSubmit={form.onSubmit}>
          <DialogHeader>
            <DialogTitle>New workspace</DialogTitle>
            <DialogDescription>
              One workspace per business, e.g. a hotel or an apartment building. You can invite your team after.
            </DialogDescription>
          </DialogHeader>
          <WorkspaceNameField value={form.name} onChange={form.setName} />
          <DialogFooter>
            <Button type="submit" disabled={!form.canSubmit}>
              {form.isPending ? "Creating…" : "Create workspace"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
