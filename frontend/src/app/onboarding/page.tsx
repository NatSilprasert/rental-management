import { Brand } from "@/components/Brand";
import { CenteredScreen } from "@/components/CenteredScreen";
import { SignedInAs } from "@/features/auth/SignedInAs";
import { OnboardingFlow } from "./_components/OnboardingFlow";

// Where a new user (or one left without a workspace) sets up a workspace.
export default function OnboardingPage() {
  return (
    <CenteredScreen header={<Brand />} footer={<SignedInAs />}>
      <OnboardingFlow />
    </CenteredScreen>
  );
}
