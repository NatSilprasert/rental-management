"use client";

import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { DeleteWorkspace } from "./_components/DeleteWorkspace";
import { WorkspaceDetails } from "./_components/WorkspaceDetails";

export default function GeneralSettingsPage() {
  const { can } = useWorkspace();

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <section className="flex flex-col gap-3 sm:gap-5">
        <div>
          <h2 className="text-xl font-semibold">General</h2>
          <p className="text-base text-muted-foreground">The name and details of this workspace</p>
        </div>
        <WorkspaceDetails />
      </section>

      {can("workspace:delete") && (
        <section className="flex flex-col gap-3 sm:gap-5">
          <div>
            <h2 className="text-xl font-semibold">Danger zone</h2>
            <p className="text-base text-muted-foreground">Actions that affect everyone in the workspace</p>
          </div>
          <DeleteWorkspace />
        </section>
      )}
    </div>
  );
}
