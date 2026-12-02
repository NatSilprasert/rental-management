import type { Dictionary } from "@/i18n/dictionaries";
import { BotIcon, DoorOpenIcon, LayoutGridIcon, type LucideIcon, SettingsIcon } from "lucide-react";

export type NavItem = { href: string; label: string; icon: LucideIcon; soon?: boolean; match?: string };

/** The sidebar's links for one workspace: `main` sits at the top, `secondary` at the bottom. */
export function workspaceNav(workspaceId: string, t: Dictionary["nav"]): { main: NavItem[]; secondary: NavItem[] } {
  const base = `/w/${workspaceId}`;
  return {
    main: [
      { href: base, label: t.overview, icon: LayoutGridIcon },
      { href: `${base}/rooms`, label: t.rooms, icon: DoorOpenIcon, match: `${base}/rooms` },
      { href: `${base}/chatbot`, label: t.chatbot, icon: BotIcon, match: `${base}/chatbot` },
    ],
    secondary: [
      { href: `${base}/settings/members`, label: t.settings, icon: SettingsIcon, match: `${base}/settings` },
    ],
  };
}
