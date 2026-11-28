"use client";

import { WorkspaceNameField } from "@/features/workspace/WorkspaceNameField";
import { useI18n } from "@/i18n/I18nProvider";
import { StepLayout } from "./StepLayout";
import type { Draft } from "./useDraft";

export function WorkspaceStep({ draft, onChange }: { draft: Draft; onChange: (change: Partial<Draft>) => void }) {
  const { t } = useI18n();

  return (
    <StepLayout
      title={t.onboarding.workspaceTitle}
      description={t.workspace.hint}
      onSubmit={() => onChange({ step: "invite" })}
      submitLabel={t.common.next}
      submitDisabled={!draft.name.trim()}
    >
      <WorkspaceNameField value={draft.name} onChange={(name) => onChange({ name })} />
    </StepLayout>
  );
}
