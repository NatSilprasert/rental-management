"use client";

import { WorkspaceNameField } from "@/features/workspace/WorkspaceNameField";
import { StepLayout } from "./StepLayout";
import type { Draft } from "./useDraft";

export function WorkspaceStep({ draft, onChange }: { draft: Draft; onChange: (change: Partial<Draft>) => void }) {
  return (
    <StepLayout
      title="Create your workspace"
      description="One workspace per business, such as a hotel"
      onSubmit={() => onChange({ step: "invite" })}
      submitLabel="Next"
      submitDisabled={!draft.name.trim()}
    >
      <WorkspaceNameField value={draft.name} onChange={(name) => onChange({ name })} />
    </StepLayout>
  );
}
