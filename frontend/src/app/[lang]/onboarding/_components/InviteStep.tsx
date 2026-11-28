"use client";

import { PlusIcon, XIcon } from "lucide-react";
import { useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { assignableRoles, roleOptions } from "@/lib/roles";
import { useI18n } from "@/i18n/I18nProvider";
import { filledInvites, type InviteError, inviteErrors, MAX_INVITES } from "./invites";
import { StepLayout } from "./StepLayout";
import type { Draft, DraftInvite } from "./useDraft";

export function InviteStep({
  draft,
  onChange,
  ownEmail,
}: {
  draft: Draft;
  onChange: (change: Partial<Draft>) => void;
  ownEmail: string;
}) {
  const { t } = useI18n();
  const [errors, setErrors] = useState<Record<number, InviteError | undefined>>({});
  // Whoever is onboarding will own the workspace.
  const roles = roleOptions(t, assignableRoles("owner"));
  const rows = draft.invites;

  const update = (key: number, change: Partial<DraftInvite>) => {
    onChange({ invites: rows.map((r) => (r.key === key ? { ...r, ...change } : r)) });
    setErrors((all) => ({ ...all, [key]: undefined }));
  };
  const add = () => {
    const key = Math.max(0, ...rows.map((r) => r.key)) + 1;
    onChange({ invites: [...rows, { key, email: "", role: "staff" }] });
  };

  return (
    <StepLayout
      title={t.onboarding.inviteTitle}
      description={t.onboarding.inviteText}
      onBack={() => onChange({ step: "workspace" })}
      onSubmit={() => {
        const found = inviteErrors(rows, ownEmail);
        setErrors(found);
        if (!Object.keys(found).length) onChange({ step: "source" });
      }}
      submitLabel={filledInvites(rows).length ? t.common.next : t.onboarding.skip}
    >
      <ul className="flex flex-col gap-3">
        {rows.map((row, i) => {
          const error = errors[row.key];
          return (
            <li key={row.key} className="flex flex-col gap-1">
              <div className="flex flex-col gap-2 sm:flex-row">
                <Input
                  type="email"
                  aria-label={t.onboarding.email(i + 1)}
                  aria-invalid={!!error}
                  placeholder="example@gmail.com"
                  value={row.email}
                  onChange={(e) => update(row.key, { email: e.target.value })}
                />
                <div className="flex gap-2">
                  <SelectField
                    value={row.role}
                    options={roles}
                    onChange={(role) => update(row.key, { role })}
                    className="sm:w-36"
                  />
                  {rows.length > 1 && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-lg"
                      aria-label={t.onboarding.removeEmail(i + 1)}
                      onClick={() => onChange({ invites: rows.filter((r) => r.key !== row.key) })}
                    >
                      <XIcon />
                    </Button>
                  )}
                </div>
              </div>
              {error && (
                <p role="alert" className="text-sm text-destructive">
                  {t.onboarding.inviteErrors[error]}
                </p>
              )}
            </li>
          );
        })}
      </ul>

      {rows.length < MAX_INVITES && (
        <Button type="button" variant="ghost" size="sm" className="self-start" onClick={add}>
          <PlusIcon />
          {t.onboarding.addAnother}
        </Button>
      )}
    </StepLayout>
  );
}
