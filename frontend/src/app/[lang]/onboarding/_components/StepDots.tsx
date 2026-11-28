"use client";

import { useI18n } from "@/i18n/I18nProvider";
import { cn } from "@/lib/utils";
import { type Step, STEPS } from "./steps";

export function StepDots({ current }: { current: Step }) {
  const { t } = useI18n();
  const index = STEPS.indexOf(current);

  return (
    <ol className="flex items-center justify-center gap-2" aria-label={t.onboarding.step(index + 1, STEPS.length)}>
      {STEPS.map((step, i) => (
        <li
          key={step}
          aria-current={i === index ? "step" : undefined}
          className={cn("h-2 rounded-full transition-all", i === index ? "w-6 bg-primary" : "w-2 bg-border")}
        />
      ))}
    </ol>
  );
}
