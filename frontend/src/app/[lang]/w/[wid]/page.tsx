"use client";

import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { Link } from "@/i18n/navigation";

export default function WorkspaceOverviewPage() {
  const { t } = useI18n();
  const { workspace, can } = useWorkspace();

  return (
    <div className="flex flex-col gap-4 sm:gap-6">
      <div>
        <h1 className="text-2xl font-semibold">{workspace.name}</h1>
        <p className="text-base text-muted-foreground">{t.overview.signedInAs(t.roles.label[workspace.role])}</p>
      </div>

      <div className="rounded-xl border bg-card px-4 py-4 sm:px-8 sm:py-6">
        <p className="text-xl font-semibold">{t.overview.comingTitle}</p>
        <p className="mt-1 text-base text-muted-foreground">
          {t.overview.comingText}
        </p>
        <div className="mt-4 flex flex-wrap gap-2">
          <Button render={<Link href={`/w/${workspace.id}/rooms`} />} nativeButton={false}>
            {t.overview.goToRooms}
          </Button>
          {can("members:manage") && (
            <Button variant="outline" render={<Link href={`/w/${workspace.id}/settings/members`} />} nativeButton={false}>
              {t.overview.inviteTeam}
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}
