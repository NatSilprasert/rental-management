import { SettingsTabs } from "./_components/SettingsTabs";

// Signed-in, client-fetched area: nothing useful to prerender, so opt out of
// instant-navigation validation (see the note in ../layout.tsx).
export const instant = false;

export default function SettingsLayout({ children }: LayoutProps<"/w/[wid]/settings">) {
  return (
    <div className="flex flex-col gap-4 sm:gap-6">
      <h1 className="text-2xl font-semibold">Settings</h1>
      <SettingsTabs />
      {children}
    </div>
  );
}
