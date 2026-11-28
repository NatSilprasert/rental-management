"use client";

import { useQueryClient } from "@tanstack/react-query";
import { PlusIcon, XIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { useRef, useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { getListInvitationsQueryKey, useCreateInvitation } from "@/lib/api/generated/invitations/invitations";
import type { CreatedInvitation, MyWorkspace, Role } from "@/lib/api/generated/model";
import { errorMessage } from "@/lib/errors";
import { assignableRoles, roleOptions } from "@/lib/roles";
import { InviteLinks } from "./InviteLinks";
import { StepLayout } from "./StepLayout";
import { stepUrl } from "./steps";

type InviteRole = Exclude<Role, "owner">;
type Row = { key: number; email: string; role: InviteRole; error?: string };

export function InviteStep({
  workspace,
  created,
  onCreated,
}: {
  workspace: MyWorkspace;
  /** Links made so far. Held by the parent so Back and Next don't lose them. */
  created: CreatedInvitation[];
  onCreated: (invitation: CreatedInvitation) => void;
}) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const roles = assignableRoles(workspace.role);
  const defaultRole: InviteRole = roles.includes("staff") ? "staff" : roles[0];
  const nextKey = useRef(1);
  const [rows, setRows] = useState<Row[]>([{ key: 0, email: "", role: defaultRole }]);
  const [sending, setSending] = useState(false);
  const invite = useCreateInvitation();

  const filled = rows.filter((r) => r.email.trim());
  const update = (key: number, change: Partial<Row>) =>
    setRows((all) => all.map((r) => (r.key === key ? { ...r, ...change } : r)));
  const newRow = (): Row => ({ key: nextKey.current++, email: "", role: defaultRole });

  const send = async () => {
    setSending(true);

    const seen = new Set(created.map((c) => c.email));
    const failed: Row[] = [];
    // One at a time, so each failure stays next to its own address.
    for (const row of filled) {
      const email = row.email.trim().toLowerCase();
      // Inviting twice would silently cancel the first link.
      if (seen.has(email)) {
        failed.push({ ...row, error: "This email is already on the list" });
        continue;
      }
      try {
        const result = await invite.mutateAsync({ wid: workspace.id, data: { email, role: row.role } });
        seen.add(email);
        onCreated(result);
      } catch (err) {
        failed.push({ ...row, error: errorMessage(err) });
      }
    }

    setRows(failed.length ? failed : [newRow()]);
    setSending(false);
    queryClient.invalidateQueries({ queryKey: getListInvitationsQueryKey(workspace.id) });
  };

  const go = (step: "workspace" | "source") => router.replace(stepUrl(workspace.id, step));

  return (
    <StepLayout
      title="Invite your team"
      description="Share each link with the person you invite"
      onBack={() => go("workspace")}
      onSubmit={() => (filled.length ? send() : go("source"))}
      submitLabel={sending ? "Creating links…" : filled.length ? "Create links" : created.length ? "Next" : "Skip"}
      busy={sending}
    >
      {created.length > 0 && <InviteLinks invitations={created} />}

      <ul className="flex flex-col gap-3">
        {rows.map((row, i) => (
          <li key={row.key} className="flex flex-col gap-1">
            <div className="flex flex-col gap-2 sm:flex-row">
              <Input
                type="email"
                aria-label={`Email ${i + 1}`}
                aria-invalid={!!row.error}
                placeholder="name@gmail.com"
                value={row.email}
                onChange={(e) => update(row.key, { email: e.target.value, error: undefined })}
              />
              <div className="flex gap-2">
                <SelectField
                  value={row.role}
                  options={roleOptions(roles)}
                  onChange={(role) => update(row.key, { role })}
                  className="sm:w-36"
                />
                {rows.length > 1 && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-lg"
                    aria-label={`Remove email ${i + 1}`}
                    onClick={() => setRows((all) => all.filter((r) => r.key !== row.key))}
                  >
                    <XIcon />
                  </Button>
                )}
              </div>
            </div>
            {row.error && (
              <p role="alert" className="text-sm text-destructive">
                {row.error}
              </p>
            )}
          </li>
        ))}
      </ul>

      <Button type="button" variant="ghost" size="sm" className="self-start" onClick={() => setRows((all) => [...all, newRow()])}>
        <PlusIcon />
        Add another
      </Button>
    </StepLayout>
  );
}
