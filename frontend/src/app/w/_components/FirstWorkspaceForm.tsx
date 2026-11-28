"use client";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useCreateWorkspaceForm } from "@/features/workspace/useCreateWorkspaceForm";
import { WorkspaceNameField } from "@/features/workspace/WorkspaceNameField";

export function FirstWorkspaceForm() {
  const form = useCreateWorkspaceForm();

  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle>
          <h1>Create your first workspace</h1>
        </CardTitle>
        <CardDescription>
          A workspace holds one business, e.g. a hotel or an apartment building. You need one to start.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <form className="flex flex-col gap-4" onSubmit={form.onSubmit}>
          <WorkspaceNameField value={form.name} onChange={form.setName} />
          <Button type="submit" size="lg" disabled={!form.canSubmit}>
            {form.isPending ? "Creating…" : "Create workspace"}
          </Button>
        </form>
        <p className="text-sm text-muted-foreground">
          Joining your team instead? Open the invite link they sent you.
        </p>
      </CardContent>
    </Card>
  );
}
