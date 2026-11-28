"use client";

import { LanguageMenu } from "@/i18n/LanguageMenu";
import type { Me, OnboardingResult } from "@/lib/api/generated/model";
import { InviteStep } from "./InviteStep";
import { SourceStep } from "./SourceStep";
import { StepArt } from "./StepArt";
import { StepDots } from "./StepDots";
import { useDraft } from "./useDraft";
import { WorkspaceStep } from "./WorkspaceStep";

/** The three steps. They only fill in a draft; the last one submits it. */
export function OnboardingSteps({ user, onDone }: { user: Me; onDone: (result: OnboardingResult) => void }) {
  const { draft, update, discard } = useDraft(user.id);

  return (
    <div className="flex w-full max-w-md flex-col items-center gap-6 sm:gap-8">
      {/* Not on the screen after Finish: switching reloads, and its links are shown only once. */}
      <LanguageMenu className="absolute top-6 right-2 max-sm:gap-1 max-sm:px-2 sm:right-6" />
      <StepArt step={draft.step} />
      {draft.step === "workspace" && <WorkspaceStep draft={draft} onChange={update} />}
      {draft.step === "invite" && <InviteStep draft={draft} onChange={update} ownEmail={user.email} />}
      {draft.step === "source" && (
        <SourceStep
          draft={draft}
          onChange={update}
          onDone={(result) => {
            discard();
            onDone(result);
          }}
        />
      )}
      <StepDots current={draft.step} />
    </div>
  );
}
