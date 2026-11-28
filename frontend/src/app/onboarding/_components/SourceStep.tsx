"use client";

import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Input } from "@/components/ui/input";
import { rememberWorkspace } from "@/features/workspace/lastWorkspace";
import { SaveReferralRequestSource as Source } from "@/lib/api/generated/model";
import { useSaveReferral } from "@/lib/api/generated/onboarding/onboarding";
import { errorMessage } from "@/lib/errors";
import { StepLayout } from "./StepLayout";
import { stepUrl } from "./steps";

const SOURCES: { value: Source; label: string }[] = [
  { value: Source.friend, label: "Friend or colleague" },
  { value: Source.facebook, label: "Facebook" },
  { value: Source.line, label: "LINE" },
  { value: Source.search, label: "Google search" },
  { value: Source.video, label: "TikTok or YouTube" },
  { value: Source.other, label: "Other" },
];

export type Answer = { source: Source | null; detail: string };

export function SourceStep({
  workspaceId,
  answer,
  onAnswer,
}: {
  workspaceId: string;
  answer: Answer;
  onAnswer: (answer: Answer) => void;
}) {
  const router = useRouter();
  const { source, detail } = answer;

  const done = () => {
    rememberWorkspace(workspaceId);
    router.replace(`/w/${workspaceId}`);
  };
  const save = useSaveReferral({
    mutation: { onSuccess: done, onError: (e) => toast.error(errorMessage(e)) },
  });

  return (
    <StepLayout
      title="How did you hear about us?"
      description="Pick one, your answer helps us improve"
      onBack={() => router.replace(stepUrl(workspaceId, "invite"))}
      onSubmit={() => {
        if (source) save.mutate({ data: { source, detail: source === Source.other ? detail : "" } });
      }}
      submitLabel={save.isPending ? "Saving…" : "Finish"}
      submitDisabled={!source}
      busy={save.isPending || save.isSuccess}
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
              onChange={() => onAnswer({ source: option.value, detail })}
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
          onChange={(e) => onAnswer({ source, detail: e.target.value })}
        />
      )}
    </StepLayout>
  );
}
