"use client";

import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Input } from "@/components/ui/input";
import { ApiError } from "@/lib/api/fetcher";
import { CompleteOnboardingRequestSource as Source, type OnboardingResult } from "@/lib/api/generated/model";
import { useCompleteOnboarding } from "@/lib/api/generated/onboarding/onboarding";
import { errorMessage } from "@/lib/errors";
import { filledInvites } from "./invites";
import { StepLayout } from "./StepLayout";
import type { Draft } from "./useDraft";

const SOURCES: { value: Source; label: string }[] = [
  { value: Source.friend, label: "Friend or colleague" },
  { value: Source.facebook, label: "Facebook" },
  { value: Source.line, label: "LINE" },
  { value: Source.search, label: "Google search" },
  { value: Source.video, label: "TikTok or YouTube" },
  { value: Source.other, label: "Other" },
];

/** The last step. Finish is the only thing that creates anything. */
export function SourceStep({
  draft,
  onChange,
  onDone,
}: {
  draft: Draft;
  onChange: (change: Partial<Draft>) => void;
  onDone: (result: OnboardingResult) => void;
}) {
  const router = useRouter();
  const { source, detail } = draft;
  const complete = useCompleteOnboarding({
    mutation: {
      onSuccess: onDone,
      onError: (e) => {
        toast.error(errorMessage(e));
        // Already finished, e.g. in another tab.
        if (e instanceof ApiError && e.status === 409) router.replace("/w");
      },
    },
  });

  return (
    <StepLayout
      title="How did you hear about us?"
      description="Pick one, your answer helps us improve"
      onBack={() => onChange({ step: "invite" })}
      onSubmit={() => {
        if (!source) return;
        complete.mutate({
          data: {
            workspaceName: draft.name.trim(),
            invitations: filledInvites(draft.invites),
            source,
            sourceDetail: source === Source.other ? detail : "",
          },
        });
      }}
      submitLabel={complete.isPending ? "Creating workspace…" : "Finish"}
      submitDisabled={!source}
      busy={complete.isPending || complete.isSuccess}
    >
      <fieldset className="grid gap-2 sm:grid-cols-2">
        <legend className="sr-only">How did you hear about us?</legend>
        {SOURCES.map((option) => (
          <label
            key={option.value}
            className="flex cursor-pointer items-center gap-3 rounded-md border border-input px-3 py-2.5 text-sm transition-colors hover:bg-muted has-checked:border-primary has-checked:bg-accent has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
          >
            <input
              type="radio"
              name="source"
              required
              value={option.value}
              checked={source === option.value}
              onChange={() => onChange({ source: option.value })}
              className="size-4 accent-primary"
            />
            {option.label}
          </label>
        ))}
      </fieldset>

      {source === Source.other && (
        <Input
          autoFocus
          maxLength={200}
          aria-label="Where did you hear about us?"
          placeholder="Tell us where"
          value={detail}
          onChange={(e) => onChange({ detail: e.target.value })}
        />
      )}
    </StepLayout>
  );
}
