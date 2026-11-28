"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Brand } from "@/components/Brand";
import { CenteredScreen } from "@/components/CenteredScreen";
import { LoadingScreen } from "@/components/Loader";
import { Button } from "@/components/ui/button";
import { SignedInAs } from "@/features/auth/SignedInAs";
import { recallWorkspace } from "@/features/workspace/lastWorkspace";
import { getGetWorkspaceQueryOptions, useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";

/** Opens the user's workspace. `RequireOnboarded` has already handled having none. */
export function WorkspaceGate() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { error, refetch } = useListWorkspaces();

  // Redirect only on a list fetched just now: the cached one may still hold a
  // workspace that was deleted or left. This has to be an effect, because Next
  // keeps visited pages mounted and re-runs effects when one is shown again.
  useEffect(() => {
    let active = true;
    refetch().then(async ({ data, isError }) => {
      if (!active || isError || !data?.length) return;
      const last = recallWorkspace();
      const target = data.find((w) => w.id === last) ?? data[0];
      // Loaded before leaving, so the workspace appears complete. If this
      // fails, the workspace page shows why.
      await queryClient.prefetchQuery(getGetWorkspaceQueryOptions(target.id));
      if (active) router.replace(`/w/${target.id}`);
    });
    return () => {
      active = false;
    };
  }, [queryClient, refetch, router]);

  if (error) {
    return (
      <CenteredScreen header={<Brand />} footer={<SignedInAs />}>
        <div className="flex flex-col items-center gap-3 text-center">
          <p className="text-base text-destructive">{errorMessage(error)}</p>
          <Button variant="outline" onClick={() => refetch()}>
            {t.common.tryAgain}
          </Button>
        </div>
      </CenteredScreen>
    );
  }

  return <LoadingScreen />;
}
