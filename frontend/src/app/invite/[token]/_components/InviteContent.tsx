"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ArrowRightIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useSignOut } from "@/features/auth/useSignOut";
import { getGetMeQueryKey } from "@/lib/api/generated/auth/auth";
import { useAcceptInvitation, usePreviewInvitation } from "@/lib/api/generated/invitations/invitations";
import { getListWorkspacesQueryKey } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { InviteHeading } from "./InviteHeading";
import { RoleSummary } from "./RoleSummary";

const BUTTON = "flex-1 rounded-xl";

/** Everything under the picture, for whichever state the invitation is in. */
export function InviteContent({ token }: { token: string }) {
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
        <InviteHeading title="Invitation not found" description="The link may be wrong or revoked" />
        <div className="flex w-full">{home("Go to home")}</div>
      </>
    );
  }

  if (invite.status !== "pending") {
    return (
      <>
        {invite.status === "accepted" ? (
          <InviteHeading title="Invitation already used" description={`You can’t join ${invite.workspaceName} with this link again`} />
        ) : (
          <InviteHeading title="Invitation expired" description={`Ask ${invite.invitedBy} for a new link`} />
        )}
        <div className="flex w-full">{home("Go to home")}</div>
      </>
    );
  }

  return (
    <>
      <InviteHeading title={`Join ${invite.workspaceName}`} description={`${invite.invitedBy} invited you to the team`} />

      <div className="flex w-full flex-col gap-3">
        <RoleSummary role={invite.role} />
        {!invite.emailMatches && (
          <p role="alert" className="rounded-xl bg-warning px-4 py-3 text-sm text-warning-foreground">
            This invite is for <span className="font-semibold break-all">{invite.email}</span>, switch accounts to accept it
          </p>
        )}
        {accept.error && (
          <p role="alert" className="rounded-xl bg-destructive/10 px-4 py-3 text-sm text-destructive">
            {errorMessage(accept.error)}
          </p>
        )}
      </div>

      <div className="flex w-full gap-3">
        {home("Not now", "ghost")}
        {invite.emailMatches ? (
          <Button size="lg" className={BUTTON} onClick={() => accept.mutate({ token })} disabled={accept.isPending}>
            {accept.isPending ? "Joining…" : "Accept invite"}
            <ArrowRightIcon />
          </Button>
        ) : (
          <Button size="lg" className={BUTTON} onClick={switchAccount}>
            Switch account
          </Button>
        )}
      </div>
    </>
  );
}
