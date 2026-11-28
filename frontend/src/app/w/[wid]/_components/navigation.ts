import { BotIcon, HouseIcon, LayoutGridIcon, type LucideIcon, SettingsIcon } from "lucide-react";

export type NavItem = { href: string; label: string; icon: LucideIcon; soon?: boolean; match?: string };

/** The sidebar's links for one workspace: `main` sits at the top, `secondary` at the bottom. */
export function workspaceNav(workspaceId: string): { main: NavItem[]; secondary: NavItem[] } {
  const base = `/w/${workspaceId}`;
  return {
    main: [
      { href: base, label: "Overview", icon: LayoutGridIcon },
      { href: `${base}/properties`, label: "Properties", icon: HouseIcon, soon: true },
      { href: `${base}/chatbot`, label: "Chatbot", icon: BotIcon, soon: true },
    ],
    secondary: [
      { href: `${base}/settings/members`, label: "Settings", icon: SettingsIcon, match: `${base}/settings` },
    ],
  };
}
