"use client";

import { PlusIcon, XIcon } from "lucide-react";
import { useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { assignableRoles, roleOptions } from "@/lib/roles";
import { filledInvites, inviteErrors, MAX_INVITES } from "./invites";
import { StepLayout } from "./StepLayout";
import type { Draft, DraftInvite } from "./useDraft";

// Whoever is onboarding will own the workspace.
const ROLES = roleOptions(assignableRoles("owner"));

export function InviteStep({
  draft,
  onChange,
  ownEmail,
}: {
  draft: Draft;
  onChange: (change: Partial<Draft>) => void;
  ownEmail: string;
}) {
  const [errors, setErrors] = useState<Record<number, string>>({});
  const rows = draft.invites;

  const update = (key: number, change: Partial<DraftInvite>) => {
    onChange({ invites: rows.map((r) => (r.key === key ? { ...r, ...change } : r)) });
    setErrors((all) => ({ ...all, [key]: "" }));
  };
  const add = () => {
    const key = Math.max(0, ...rows.map((r) => r.key)) + 1;
    onChange({ invites: [...rows, { key, email: "", role: "staff" }] });
  };

  return (
    <StepLayout
      title="Invite your team"
      description="You’ll get their links after you finish"
      onBack={() => onChange({ step: "workspace" })}
      onSubmit={() => {
        const found = inviteErrors(rows, ownEmail);
        setErrors(found);
        if (!Object.keys(found).length) onChange({ step: "source" });
      }}
      submitLabel={filledInvites(rows).length ? "Next" : "Skip"}
    >
      <ul className="flex flex-col gap-3">
        {rows.map((row, i) => (
          <li key={row.key} className="flex flex-col gap-1">
            <div className="flex flex-col gap-2 sm:flex-row">
              <Input
                type="email"
                aria-label={`Email ${i + 1}`}
                aria-invalid={!!errors[row.key]}
                placeholder="example@gmail.com"
                value={row.email}
                onChange={(e) => update(row.key, { email: e.target.value })}
              />
              <div className="flex gap-2">
                <SelectField
                  value={row.role}
                  options={ROLES}
                  onChange={(role) => update(row.key, { role })}
                  className="sm:w-36"
                />
                {rows.length > 1 && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-lg"
                    aria-label={`Remove email ${i + 1}`}
                    onClick={() => onChange({ invites: rows.filter((r) => r.key !== row.key) })}
                  >
                    <XIcon />
                  </Button>
                )}
              </div>
            </div>
            {errors[row.key] && (
              <p role="alert" className="text-sm text-destructive">
                {errors[row.key]}
              </p>
            )}
          </li>
        ))}
      </ul>

      {rows.length < MAX_INVITES && (
        <Button type="button" variant="ghost" size="sm" className="self-start" onClick={add}>
          <PlusIcon />
          Add another
        </Button>
      )}
    </StepLayout>
  );
}
