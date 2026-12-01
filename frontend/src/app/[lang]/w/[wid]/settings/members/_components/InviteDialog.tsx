"use client";

import { useQueryClient } from "@tanstack/react-query";
import { CheckIcon, CopyIcon } from "lucide-react";
import { useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { getListInvitationsQueryKey, useCreateInvitation } from "@/lib/api/generated/invitations/invitations";
import type { CreatedInvitation, Role } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { assignableRoles, roleOptions } from "@/lib/roles";
import { formatDate } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { useToast } from "@/lib/useToast";

export function InviteDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const options = assignableRoles(workspace.role);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<Exclude<Role, "owner">>(options.includes("staff") ? "staff" : options[0]);
  const [created, setCreated] = useState<CreatedInvitation | null>(null);
  const queryClient = useQueryClient();

  const invite = useCreateInvitation({
    mutation: {
      onSuccess: (inv) => {
        setCreated(inv);
        queryClient.invalidateQueries({ queryKey: getListInvitationsQueryKey(workspace.id) });
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  const close = (next: boolean) => {
    onOpenChange(next);
    if (!next) {
      setCreated(null);
      setEmail("");
    }
  };

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent>
        {created ? (
          <InviteLink invitation={created} onDone={() => close(false)} />
        ) : (
          <form
            className="flex flex-col gap-4"
            onSubmit={(e) => {
              e.preventDefault();
              invite.mutate({ wid: workspace.id, data: { email, role } });
            }}
          >
            <DialogHeader>
              <DialogTitle>{t.inviteDialog.title(workspace.name)}</DialogTitle>
              <DialogDescription>{t.inviteDialog.description}</DialogDescription>
            </DialogHeader>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="invite-email">{t.inviteDialog.email}</Label>
              <Input
                id="invite-email"
                type="email"
                required
                autoFocus
                placeholder="example@gmail.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="invite-role">{t.inviteDialog.role}</Label>
              <SelectField id="invite-role" value={role} options={roleOptions(t, options)} onChange={setRole} />
            </div>
            <DialogFooter>
              <Button type="submit" disabled={invite.isPending}>
                {invite.isPending ? t.inviteDialog.creating : t.inviteDialog.create}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}

function InviteLink({ invitation, onDone }: { invitation: CreatedInvitation; onDone: () => void }) {
  const { locale, t } = useI18n();
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(invitation.inviteUrl);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="flex flex-col gap-4">
      <DialogHeader>
        <DialogTitle>{t.inviteDialog.readyTitle}</DialogTitle>
        <DialogDescription>
          {t.inviteDialog.readyText(
            invitation.email,
            t.roles.label[invitation.role],
            formatDate(locale, invitation.expiresAt),
          )}
        </DialogDescription>
      </DialogHeader>
      <div className="flex gap-2">
        <Input readOnly value={invitation.inviteUrl} onFocus={(e) => e.currentTarget.select()} className="font-mono sm:text-sm" />
        <Button variant="outline" size="icon-lg" onClick={copy} aria-label={t.common.copyLink}>
          {copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </div>
      <p className="text-sm text-muted-foreground">{t.inviteDialog.copyOnce}</p>
      <DialogFooter>
        <Button onClick={onDone}>{t.common.done}</Button>
      </DialogFooter>
    </div>
  );
}
