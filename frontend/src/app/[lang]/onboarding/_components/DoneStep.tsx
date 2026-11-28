"use client";

import { ArrowRightIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { OnboardingLink } from "@/lib/api/generated/model";
import { useI18n } from "@/i18n/I18nProvider";
import { InviteLinks } from "./InviteLinks";
import { StepArt } from "./StepArt";

/** After Finish, when people were invited: the only time their links are shown. */
export function DoneStep({ links, onContinue }: { links: OnboardingLink[]; onContinue: () => void }) {
  const { t } = useI18n();

  return (
    <div className="flex w-full max-w-md flex-col items-center gap-6 sm:gap-8">
      <StepArt step="invite" />
      <div className="flex flex-col gap-2 text-center">
        <h1 className="text-2xl font-semibold">{t.onboarding.shareTitle}</h1>
        <p className="text-base text-muted-foreground">{t.onboarding.shareText}</p>
      </div>
      <InviteLinks links={links} />
      <Button size="lg" className="w-full rounded-xl" onClick={onContinue}>
        {t.onboarding.goToWorkspace}
        <ArrowRightIcon />
      </Button>
    </div>
  );
}
