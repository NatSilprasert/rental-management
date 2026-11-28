import { cn } from "@/lib/utils";
import { type Step, STEPS } from "./steps";

export function StepDots({ current }: { current: Step }) {
  const index = STEPS.indexOf(current);

  return (
    <ol className="flex items-center justify-center gap-2" aria-label={`Step ${index + 1} of ${STEPS.length}`}>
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
