"use client";

import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { DeleteWorkspace } from "./_components/DeleteWorkspace";
import { WorkspaceDetails } from "./_components/WorkspaceDetails";

export default function GeneralSettingsPage() {
  const { t } = useI18n();
  const { can } = useWorkspace();

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <section className="flex flex-col gap-3 sm:gap-5">
        <div>
          <h2 className="text-xl font-semibold">{t.general.title}</h2>
          <p className="text-base text-muted-foreground">{t.general.subtitle}</p>
        </div>
        <WorkspaceDetails />
      </section>

      {can("workspace:delete") && (
        <section className="flex flex-col gap-3 sm:gap-5">
          <div>
            <h2 className="text-xl font-semibold">{t.general.dangerTitle}</h2>
            <p className="text-base text-muted-foreground">{t.general.dangerText}</p>
          </div>
          <DeleteWorkspace />
        </section>
      )}
    </div>
  );
}
