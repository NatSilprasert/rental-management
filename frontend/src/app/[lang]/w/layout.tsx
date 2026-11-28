import { Suspense } from "react";
import { Skeleton } from "@/components/ui/skeleton";
import { RequireOnboarded } from "@/features/auth/RequireOnboarded";

// Every page under /w needs a registered user with a workspace. The guard reads the pathname, which
// must sit inside Suspense when cacheComponents is on.
export default function AppLayout({ children }: LayoutProps<"/[lang]/w">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-1 items-center justify-center p-6">
          <Skeleton className="h-64 w-full max-w-md rounded-xl" />
        </div>
      }
    >
      <RequireOnboarded>{children}</RequireOnboarded>
    </Suspense>
  );
}
