import { Suspense } from "react";
import { Skeleton } from "@/components/ui/skeleton";
import { RequireWorkspace } from "@/features/workspace/RequireWorkspace";

// Every page under /w needs a workspace. The guard reads the pathname, which
// must sit inside Suspense when cacheComponents is on.
export default function AppLayout({ children }: LayoutProps<"/w">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-1 items-center justify-center p-6">
          <Skeleton className="h-64 w-full max-w-md rounded-xl" />
        </div>
      }
    >
      <RequireWorkspace>{children}</RequireWorkspace>
    </Suspense>
  );
}
