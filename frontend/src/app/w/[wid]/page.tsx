"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { ROLE_LABEL } from "@/lib/roles";

export default function WorkspaceOverviewPage() {
  const { workspace, can } = useWorkspace();

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-3xl font-semibold">{workspace.name}</h1>
        <p className="text-base text-muted-foreground">You’re signed in as {ROLE_LABEL[workspace.role].toLowerCase()}.</p>
      </div>

      <div className="rounded-3xl border-2 bg-card px-8 py-6">
        <p className="text-xl font-semibold">Properties and rooms are coming next</p>
        <p className="mt-1 text-base text-muted-foreground">
          Once they’re in, this page will show occupancy and recent chatbot conversations.
        </p>
        {can("members:manage") && (
          <Button className="mt-4" variant="outline" render={<Link href={`/w/${workspace.id}/settings/members`} />} nativeButton={false}>
            Invite your team
          </Button>
        )}
      </div>
    </div>
  );
}
