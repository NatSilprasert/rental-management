"use client";

import { useQueryClient } from "@tanstack/react-query";
import { CheckIcon, CopyIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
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
import { errorMessage } from "@/lib/errors";
import { assignableRoles, ROLE_LABEL, roleOptions } from "@/lib/roles";

export function InviteDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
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
              <DialogTitle>Invite to {workspace.name}</DialogTitle>
              <DialogDescription>They’ll need to sign in with this Google account to accept.</DialogDescription>
            </DialogHeader>
            <div className="flex flex-col gap-2">
              <Label htmlFor="invite-email">Email</Label>
              <Input
                id="invite-email"
                type="email"
                required
                autoFocus
                placeholder="name@gmail.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-2">
              <Label htmlFor="invite-role">Role</Label>
              <SelectField id="invite-role" value={role} options={roleOptions(options)} onChange={setRole} />
            </div>
            <DialogFooter>
              <Button type="submit" disabled={invite.isPending}>
                {invite.isPending ? "Creating link…" : "Create invite link"}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}

function InviteLink({ invitation, onDone }: { invitation: CreatedInvitation; onDone: () => void }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(invitation.inviteUrl);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="flex flex-col gap-4">
      <DialogHeader>
        <DialogTitle>Invite link ready</DialogTitle>
        <DialogDescription>
          Send this link to {invitation.email} (LINE, email, anything). It works once, for{" "}
          {ROLE_LABEL[invitation.role].toLowerCase()} access, until{" "}
          {new Date(invitation.expiresAt).toLocaleDateString("th-TH", { dateStyle: "medium" })}.
        </DialogDescription>
      </DialogHeader>
      <div className="flex gap-2">
        <Input readOnly value={invitation.inviteUrl} onFocus={(e) => e.currentTarget.select()} className="font-mono text-sm" />
        <Button variant="outline" size="icon-lg" onClick={copy} aria-label="Copy link">
          {copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </div>
      <p className="text-sm text-muted-foreground">This link won’t be shown again. You can revoke it below and create a new one.</p>
      <DialogFooter>
        <Button onClick={onDone}>Done</Button>
      </DialogFooter>
    </div>
  );
}
