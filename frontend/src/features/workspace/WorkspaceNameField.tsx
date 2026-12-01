"use client";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useI18n } from "@/i18n/I18nProvider";

export function WorkspaceNameField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  const { t } = useI18n();

  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor="new-ws-name">{t.workspace.name}</Label>
      <Input
        id="new-ws-name"
        autoFocus
        required
        maxLength={100}
        placeholder={t.workspace.namePlaceholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}
