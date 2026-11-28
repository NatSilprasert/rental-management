import type { OnboardingInvitee } from "@/lib/api/generated/model";
import type { DraftInvite } from "./useDraft";

export const MAX_INVITES = 20;

/** The rows with an email, ready to send. */
export const filledInvites = (rows: DraftInvite[]): OnboardingInvitee[] =>
  rows.filter((r) => r.email.trim()).map((r) => ({ email: r.email.trim().toLowerCase(), role: r.role }));

/**
 * Problems by row key. Caught here because a bad row would otherwise only fail
 * at Finish, and take the whole setup with it.
 */
export function inviteErrors(rows: DraftInvite[], ownEmail: string) {
  const errors: Record<number, string> = {};
  const seen = new Set<string>();
  for (const row of rows) {
    const email = row.email.trim().toLowerCase();
    if (!email) continue;
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) errors[row.key] = "Enter a full email address";
    else if (email === ownEmail.toLowerCase()) errors[row.key] = "That’s your own email";
    else if (seen.has(email)) errors[row.key] = "This email is already on the list";
    seen.add(email);
  }
  return errors;
}
