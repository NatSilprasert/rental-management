import { Suspense } from "react";
import { InviteCard } from "./_components/InviteCard";

export default function InvitePage() {
  return (
    <Suspense>
      <InviteCard />
    </Suspense>
  );
}
