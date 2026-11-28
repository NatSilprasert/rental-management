"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { Brand } from "@/components/Brand";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useGetMe, useLogout } from "@/lib/api/generated/auth/auth";
import { useAcceptInvitation, usePreviewInvitation } from "@/lib/api/generated/invitations/invitations";
import { getListWorkspacesQueryKey } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { ROLE_DESCRIPTION, ROLE_LABEL } from "@/lib/roles";

export function InviteCard() {
  const { token } = useParams<{ token: string }>();
  const router = useRouter();
  const queryClient = useQueryClient();
  const { data: me } = useGetMe();
  const { data: invite, error, isPending } = usePreviewInvitation(token);
  const accept = useAcceptInvitation({
    mutation: {
      onSuccess: (ws) => {
        queryClient.invalidateQueries({ queryKey: getListWorkspacesQueryKey() });
        router.push(`/w/${ws.id}`);
      },
    },
  });
  const logout = useLogout({
    mutation: {
      onSettled: () => {
        queryClient.clear();
        router.replace(`/login?redirect=${encodeURIComponent(`/invite/${token}`)}`);
      },
    },
  });

  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-6 p-6">
      <Brand href="/w" className="text-3xl" />
      <Card className="w-full max-w-md">
        {isPending && (
          <CardContent className="flex flex-col gap-3 py-6">
            <Skeleton className="h-6 w-2/3" />
            <Skeleton className="h-4 w-full" />
          </CardContent>
        )}

        {error && (
          <>
            <CardHeader>
              <CardTitle>Invitation not found</CardTitle>
              <CardDescription>{errorMessage(error)}. The link may be wrong or revoked.</CardDescription>
            </CardHeader>
            <CardFooter>
              <Button variant="outline" render={<Link href="/w" />} nativeButton={false}>
                Go to my workspaces
              </Button>
            </CardFooter>
          </>
        )}

        {invite && (
          <>
            <CardHeader>
              <CardTitle>Join {invite.workspaceName}</CardTitle>
              <CardDescription>
                {invite.invitedBy} invited {invite.email} as{" "}
                <span className="font-semibold text-foreground">{ROLE_LABEL[invite.role]}</span>:{" "}
                {ROLE_DESCRIPTION[invite.role].toLowerCase()}.
              </CardDescription>
            </CardHeader>

            <CardContent>
              {invite.status === "accepted" && <Notice>This invitation has already been used.</Notice>}
              {invite.status === "expired" && <Notice>This invitation has expired. Ask {invite.invitedBy} for a new one.</Notice>}
              {invite.status === "pending" && !invite.emailMatches && (
                <Notice>
                  You’re signed in as {me?.email}. Sign in with {invite.email} to accept.
                </Notice>
              )}
              {accept.error && <Notice>{errorMessage(accept.error)}</Notice>}
            </CardContent>

            <CardFooter className="gap-2">
              {invite.status === "pending" && invite.emailMatches && (
                <Button onClick={() => accept.mutate({ token })} disabled={accept.isPending}>
                  {accept.isPending ? "Joining…" : "Accept invitation"}
                </Button>
              )}
              {invite.status === "pending" && !invite.emailMatches && (
                <Button onClick={() => logout.mutate()}>Switch account</Button>
              )}
              <Button variant="ghost" render={<Link href="/w" />} nativeButton={false}>
                Not now
              </Button>
            </CardFooter>
          </>
        )}
      </Card>
    </main>
  );
}

function Notice({ children }: { children: React.ReactNode }) {
  return <p className="rounded-md bg-muted px-4 py-3 text-sm">{children}</p>;
}
