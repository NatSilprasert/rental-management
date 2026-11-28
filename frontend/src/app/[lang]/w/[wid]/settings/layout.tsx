import { getI18n } from "@/i18n/server";
import { SettingsTabs } from "./_components/SettingsTabs";

// Signed-in, client-fetched area: nothing useful to prerender, so opt out of
// instant-navigation validation (see the note in ../layout.tsx).
export const instant = false;

export default async function SettingsLayout({ children }: LayoutProps<"/[lang]/w/[wid]/settings">) {
  const { t } = await getI18n();

  return (
    <div className="flex flex-col gap-4 sm:gap-6">
      <h1 className="text-2xl font-semibold">{t.settings.title}</h1>
      <SettingsTabs />
      {children}
    </div>
  );
}
