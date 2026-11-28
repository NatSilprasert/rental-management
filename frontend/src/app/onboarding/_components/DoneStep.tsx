"use client";

import { ArrowRightIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { OnboardingLink } from "@/lib/api/generated/model";
import { InviteLinks } from "./InviteLinks";
import { StepArt } from "./StepArt";

/** After Finish, when people were invited: the only time their links are shown. */
export function DoneStep({ links, onContinue }: { links: OnboardingLink[]; onContinue: () => void }) {
  return (
    <div className="flex w-full max-w-md flex-col items-center gap-6 sm:gap-8">
      <StepArt step="invite" />
      <div className="flex flex-col gap-2 text-center">
        <h1 className="text-2xl font-semibold">Share your invite links</h1>
        <p className="text-base text-muted-foreground">Copy them now, they won’t be shown again</p>
      </div>
      <InviteLinks links={links} />
      <Button size="lg" className="w-full rounded-xl" onClick={onContinue}>
        Go to workspace
        <ArrowRightIcon />
      </Button>
    </div>
  );
}
