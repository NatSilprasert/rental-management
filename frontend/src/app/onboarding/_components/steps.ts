export type Step = "workspace" | "invite" | "source";

export const STEPS: Step[] = ["workspace", "invite", "source"];

export const stepUrl = (workspaceId: string, step: Step) => `/onboarding?w=${workspaceId}&step=${step}`;
