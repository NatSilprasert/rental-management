import { useEffect, useState } from "react";
import type { CompleteOnboardingRequestSource, OnboardingInviteeRole } from "@/lib/api/generated/model";
import type { Step } from "./steps";

export type DraftInvite = { key: number; email: string; role: OnboardingInviteeRole };

/** What's been filled in so far. Nothing reaches the server until Finish. */
export type Draft = {
  step: Step;
  name: string;
  invites: DraftInvite[];
  source: CompleteOnboardingRequestSource | null;
  detail: string;
};

const EMPTY: Draft = {
  step: "workspace",
  name: "",
  invites: [{ key: 0, email: "", role: "staff" }],
  source: null,
  detail: "",
};

const storageKey = (userId: string) => `rentique:onboarding:${userId}`;

function load(userId: string): Draft {
  try {
    const saved = window.sessionStorage.getItem(storageKey(userId));
    return saved ? { ...EMPTY, ...(JSON.parse(saved) as Partial<Draft>) } : EMPTY;
  } catch {
    return EMPTY; // storage blocked or unreadable: start over
  }
}

/**
 * Keeps the answers for this tab, per user, so a reload or signing in again
 * doesn't lose them. Only call it in the browser.
 */
export function useDraft(userId: string) {
  const [draft, setDraft] = useState(() => load(userId));

  useEffect(() => {
    try {
      window.sessionStorage.setItem(storageKey(userId), JSON.stringify(draft));
    } catch {}
  }, [userId, draft]);

  return {
    draft,
    update: (change: Partial<Draft>) => setDraft((d) => ({ ...d, ...change })),
    discard: () => {
      try {
        window.sessionStorage.removeItem(storageKey(userId));
      } catch {}
    },
  };
}
