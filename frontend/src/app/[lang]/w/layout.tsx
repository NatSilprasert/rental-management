import { Suspense } from "react";
import { LoadingScreen } from "@/components/Loader";
import { RequireOnboarded } from "@/features/auth/RequireOnboarded";

// Every page under /w needs a registered user with a workspace. The guard reads the pathname, which
// must sit inside Suspense when cacheComponents is on.
export default function AppLayout({ children }: LayoutProps<"/[lang]/w">) {
  return (
    <Suspense fallback={<LoadingScreen />}>
      <RequireOnboarded>{children}</RequireOnboarded>
    </Suspense>
  );
}
