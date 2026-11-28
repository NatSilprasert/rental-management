import { Suspense } from "react";
import { Brand } from "@/components/Brand";
import { CenteredScreen } from "@/components/CenteredScreen";
import { Skeleton } from "@/components/ui/skeleton";
import { SignedInAs } from "@/features/auth/SignedInAs";
import { OnboardingFlow } from "./_components/OnboardingFlow";

// Where a user without a workspace sets up their first one.
export default function OnboardingPage() {
  return (
    <CenteredScreen header={<Brand />} footer={<SignedInAs />}>
      {/* The step comes from the query string, which must be read inside Suspense. */}
      <Suspense fallback={<Skeleton className="h-96 w-full max-w-md rounded-xl" />}>
        <OnboardingFlow />
      </Suspense>
    </CenteredScreen>
  );
}
