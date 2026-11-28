/* eslint-disable @next/next/no-img-element -- a small local picture needs no image optimisation */
"use client";

import { useParams } from "next/navigation";
import { Brand } from "@/components/Brand";
import { CenteredScreen } from "@/components/CenteredScreen";
import { SignedInAs } from "@/features/auth/SignedInAs";
import { InviteContent } from "./InviteContent";

export function InviteScreen() {
  const { token } = useParams<{ token: string }>();

  return (
    <CenteredScreen
      header={<Brand href="/w" />}
      footer={<SignedInAs returnTo={`/invite/${token}`} />}
    >
      <div className="flex w-full max-w-md flex-col items-center gap-6 text-center sm:gap-8">
        <img src="/illustrations/join-team.webp" alt="" className="h-44 max-w-full object-contain sm:h-60" />
        <InviteContent token={token} />
      </div>
    </CenteredScreen>
  );
}
