"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { rememberWorkspace } from "@/features/workspace/lastWorkspace";
import { getGetMeQueryKey, useGetMe } from "@/lib/api/generated/auth/auth";
import type { OnboardingResult } from "@/lib/api/generated/model";
import { getListWorkspacesQueryKey, useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { useI18n } from "@/i18n/I18nProvider";
import { useRouter } from "@/i18n/navigation";
import { DoneStep } from "./DoneStep";
import { OnboardingSteps } from "./OnboardingSteps";

export function OnboardingFlow() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { data: me, error: meError, refetch: refetchMe } = useGetMe();
  const { data: workspaces, error: listError, refetch: refetchList } = useListWorkspaces();
  const [result, setResult] = useState<OnboardingResult | null>(null);

  // Checked on arrival only: someone already set up has nothing to do here.
  useEffect(() => {
    let active = true;
    Promise.all([refetchMe(), refetchList()]).then(([user, list]) => {
      if (!active || user.isError || list.isError) return;
      if (user.data?.onboardingCompleted && list.data?.length) router.replace("/w");
    });
    return () => {
      active = false;
    };
  }, [refetchMe, refetchList, router]);

  const open = (workspaceId: string) => {
    rememberWorkspace(workspaceId);
    router.replace(`/w/${workspaceId}`);
  };

  const finish = (created: OnboardingResult) => {
    // With invitations, stay to hand out the links; otherwise go straight in.
    if (created.invitations.length) setResult(created);
    else open(created.workspaceId);
    queryClient.invalidateQueries({ queryKey: getGetMeQueryKey() });
    queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
  };

  if (result) return <DoneStep links={result.invitations} onContinue={() => open(result.workspaceId)} />;

  const error = meError ?? listError;
  if (error) {
    return (
      <div className="flex flex-col items-center gap-3 text-center">
        <p className="text-base text-destructive">{errorMessage(error)}</p>
        <Button
          variant="outline"
          onClick={() => {
            refetchMe();
            refetchList();
          }}
        >
          {t.common.tryAgain}
        </Button>
      </div>
    );
  }

  if (!me || !workspaces || (me.onboardingCompleted && workspaces.length)) {
    return <Skeleton className="h-96 w-full max-w-md rounded-xl" />;
  }

  return <OnboardingSteps key={me.id} user={me} onDone={finish} />;
}
