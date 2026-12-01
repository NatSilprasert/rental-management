"use client";

import { Input } from "@/components/ui/input";
import { ApiError } from "@/lib/api/fetcher";
import { CompleteOnboardingRequestSource as Source, type OnboardingResult } from "@/lib/api/generated/model";
import { useCompleteOnboarding } from "@/lib/api/generated/onboarding/onboarding";
import { useErrorMessage } from "@/lib/errors";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";
import { useToast } from "@/lib/useToast";
import { filledInvites } from "./invites";
import { StepLayout } from "./StepLayout";
import type { Draft } from "./useDraft";

// In the order shown.
const SOURCES: Source[] = [Source.friend, Source.facebook, Source.line, Source.search, Source.video, Source.other];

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
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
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
      title={t.onboarding.sourceTitle}
      description={t.onboarding.sourceText}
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
      submitLabel={complete.isPending ? t.onboarding.finishing : t.onboarding.finish}
      submitDisabled={!source}
      busy={complete.isPending || complete.isSuccess}
    >
      <fieldset className="grid gap-2 sm:grid-cols-2">
        <legend className="sr-only">{t.onboarding.sourceTitle}</legend>
        {SOURCES.map((value) => (
          <label
            key={value}
            className="flex cursor-pointer items-center gap-3 rounded-md border border-input px-3 py-2.5 text-sm transition-colors hover:bg-muted has-checked:border-primary has-checked:bg-accent has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
          >
            <input
              type="radio"
              name="source"
              required
              value={value}
              checked={source === value}
              onChange={() => onChange({ source: value })}
              className="size-4 accent-primary"
            />
            {t.onboarding.sources[value]}
          </label>
        ))}
      </fieldset>

      {source === Source.other && (
        <Input
          autoFocus
          maxLength={200}
          aria-label={t.onboarding.otherLabel}
          placeholder={t.onboarding.otherPlaceholder}
          value={detail}
          onChange={(e) => onChange({ detail: e.target.value })}
        />
      )}
    </StepLayout>
  );
}
