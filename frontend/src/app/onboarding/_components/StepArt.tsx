/* eslint-disable @next/next/no-img-element -- small local pictures need no image optimisation */
import type { Step } from "./steps";

// One drawing per step, in public/onboarding/.
const ART: Partial<Record<Step, string>> = {
  workspace: "/onboarding/workspace.webp",
  invite: "/onboarding/invite.webp",
  source: "/onboarding/source.webp",
};

/** The picture above each step. */
export function StepArt({ step }: { step: Step }) {
  const src = ART[step];
  if (!src) return null;

  return <img src={src} alt="" className="h-36 max-w-full shrink-0 object-contain sm:h-48" />;
}
