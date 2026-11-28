"use client";

import { useEffect } from "react";
import { LoadingScreen } from "@/components/Loader";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/i18n/I18nProvider";
import { usePathname, useRouter } from "@/i18n/navigation";
import { useGetMe } from "@/lib/api/generated/auth/auth";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";

/**
 * Lets in only users who finished registering and belong to a workspace; the
 * rest go to onboarding. The API enforces access itself; this only decides
 * which screen to show.
 */
export function RequireOnboarded({ children }: { children: React.ReactNode }) {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const router = useRouter();
  const pathname = usePathname();
  const { data: me, error: meError, refetch: refetchMe } = useGetMe();
  const { data: workspaces, error: listError, refetch: refetchList } = useListWorkspaces();

  // Checked again on every page change, and only answers fetched just now can
  // send someone away: cached ones may be from before they joined.
  useEffect(() => {
    let active = true;
    Promise.all([refetchMe(), refetchList()]).then(([user, list]) => {
      if (!active || user.isError || list.isError || !user.data || !list.data) return;
      if (!user.data.onboardingCompleted || list.data.length === 0) router.replace("/onboarding");
    });
    return () => {
      active = false;
    };
  }, [pathname, refetchMe, refetchList, router]);

  if (me?.onboardingCompleted && workspaces?.length) return children;

  const error = meError ?? listError;
  if (!error) return <LoadingScreen />;

  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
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
