"use client";

import { useI18n } from "@/i18n/I18nProvider";
import { ArrowLeftIcon, ArrowRightIcon } from "lucide-react";
import { Button } from "@/components/ui/button";

const BUTTON = "flex-1 rounded-xl";

/** A step: centred title and subtext, its fields, then Back and the step's main action. */
export function StepLayout({
  title,
  description,
  onSubmit,
  onBack,
  submitLabel,
  submitDisabled,
  busy,
  children,
}: {
  title: string;
  description: string;
  onSubmit: () => void;
  /** Leave out on step 1: there is nothing to go back to. */
  onBack?: () => void;
  submitLabel: string;
  submitDisabled?: boolean;
  busy?: boolean;
  children: React.ReactNode;
}) {
  const { t } = useI18n();

  return (
    <form
      className="flex w-full flex-col gap-6 sm:gap-8"
      onSubmit={(e) => {
        e.preventDefault();
        if (!submitDisabled && !busy) onSubmit();
      }}
    >
      <div className="flex flex-col gap-2 text-center">
        <h1 className="text-2xl font-semibold">{title}</h1>
        <p className="text-base text-muted-foreground">{description}</p>
      </div>

      <div className="flex flex-col gap-4">{children}</div>

      <div className="flex gap-3">
        {onBack && (
          <Button type="button" size="lg" variant="ghost" className={`${BUTTON} bg-muted`} onClick={onBack} disabled={busy}>
            <ArrowLeftIcon />
            {t.common.back}
          </Button>
        )}
        <Button type="submit" size="lg" className={BUTTON} disabled={submitDisabled || busy}>
          {submitLabel}
          <ArrowRightIcon />
        </Button>
      </div>
    </form>
  );
}
