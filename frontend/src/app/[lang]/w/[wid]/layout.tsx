import { Suspense } from "react";
import { LoadingScreen } from "@/components/Loader";
import { WorkspaceShell } from "./_components/WorkspaceShell";

// The shell reads the :wid param on the client, which must sit inside
// Suspense when cacheComponents is on.
//
// Everything under /w/[wid] is behind sign-in and loads its data on the
// client (TanStack Query), so there's no static shell worth prerendering.
// Opt out of instant-navigation validation instead of restructuring for it.
export const instant = false;

export default function WorkspaceLayout({ children }: LayoutProps<"/[lang]/w/[wid]">) {
  return (
    <Suspense fallback={<LoadingScreen />}>
      <WorkspaceShell>{children}</WorkspaceShell>
    </Suspense>
  );
}
