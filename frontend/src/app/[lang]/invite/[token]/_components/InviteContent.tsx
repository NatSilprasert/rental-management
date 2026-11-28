"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ArrowRightIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useSignOut } from "@/features/auth/useSignOut";
import { getGetMeQueryKey } from "@/lib/api/generated/auth/auth";
import { useAcceptInvitation, usePreviewInvitation } from "@/lib/api/generated/invitations/invitations";
import { getListWorkspacesQueryKey } from "@/lib/api/generated/workspaces/workspaces";
import { useErrorMessage } from "@/lib/errors";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, useRouter } from "@/i18n/navigation";
import { InviteHeading } from "./InviteHeading";
import { RoleSummary } from "./RoleSummary";

const BUTTON = "flex-1 rounded-xl";

/** Everything under the picture, for whichever state the invitation is in. */
export function InviteContent({ token }: { token: string }) {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { data: invite, error, isPending } = usePreviewInvitation(token);
  const switchAccount = useSignOut(`/invite/${token}`);
  const accept = useAcceptInvitation({
    mutation: {
      onSuccess: (ws) => {
        // Joining also completes registration.
        queryClient.invalidateQueries({ queryKey: getGetMeQueryKey() });
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        router.push(`/w/${ws.id}`);
      },
    },
  });

  const home = (label: string, variant: "default" | "ghost" = "default") => (
    <Button
      size="lg"
      variant={variant}
      className={variant === "ghost" ? `${BUTTON} bg-muted` : BUTTON}
      render={<Link href="/w" />}
      nativeButton={false}
    >
      {label}
    </Button>
  );

  if (isPending) {
    return (
      <div className="flex w-full flex-col items-center gap-3">
        <Skeleton className="h-9 w-2/3" />
        <Skeleton className="h-5 w-1/2" />
        <Skeleton className="mt-4 h-20 w-full rounded-xl" />
      </div>
    );
  }

  if (error) {
    return (
      <>
        <InviteHeading title={t.invite.notFoundTitle} description={t.invite.notFoundText} />
        <div className="flex w-full">{home(t.common.goHome)}</div>
      </>
    );
  }

  if (invite.status !== "pending") {
    return (
      <>
        {invite.status === "accepted" ? (
          <InviteHeading title={t.invite.usedTitle} description={t.invite.usedText(invite.workspaceName)} />
        ) : (
          <InviteHeading title={t.invite.expiredTitle} description={t.invite.expiredText(invite.invitedBy)} />
        )}
        <div className="flex w-full">{home(t.common.goHome)}</div>
      </>
    );
  }

  return (
    <>
      <InviteHeading title={t.invite.joinTitle(invite.workspaceName)} description={t.invite.joinText(invite.invitedBy)} />

      <div className="flex w-full flex-col gap-3">
        <RoleSummary role={invite.role} />
        {!invite.emailMatches && (
          <p role="alert" className="rounded-xl bg-warning px-4 py-3 text-sm text-warning-foreground">
            {t.invite.wrongAccountBefore} <span className="font-semibold break-all">{invite.email}</span>
            {t.invite.wrongAccountAfter}
          </p>
        )}
        {accept.error && (
          <p role="alert" className="rounded-xl bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {errorMessage(accept.error)}
          </p>
        )}
      </div>

      <div className="flex w-full gap-3">
        {home(t.invite.notNow, "ghost")}
        {invite.emailMatches ? (
          <Button size="lg" className={BUTTON} onClick={() => accept.mutate({ token })} disabled={accept.isPending}>
            {accept.isPending ? t.invite.joining : t.invite.accept}
            <ArrowRightIcon />
          </Button>
        ) : (
          <Button size="lg" className={BUTTON} onClick={switchAccount}>
            {t.invite.switchAccount}
          </Button>
        )}
      </div>
    </>
  );
}
