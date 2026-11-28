import { Suspense } from "react";
import { InviteScreen } from "./_components/InviteScreen";

export default function InvitePage() {
  return (
    <Suspense>
      <InviteScreen />
    </Suspense>
  );
}
