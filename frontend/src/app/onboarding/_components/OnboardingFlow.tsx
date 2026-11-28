"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { CreatedInvitation } from "@/lib/api/generated/model";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { errorMessage } from "@/lib/errors";
import { InviteStep } from "./InviteStep";
import { type Answer, SourceStep } from "./SourceStep";
import { StepArt } from "./StepArt";
import { StepDots } from "./StepDots";
import { type Step, STEPS } from "./steps";
import { CreateWorkspaceStep, RenameWorkspaceStep } from "./WorkspaceStep";

/**
 * It starts without a workspace. Once one exists it's carried in the URL
 * (`?w=…&step=…`), so a reload stays where it was and Back works.
 */
export function OnboardingFlow() {
  const router = useRouter();
  const params = useSearchParams();
  const workspaceId = params.get("w");
  const requested = STEPS.find((s) => s === params.get("step"));
  const step: Step = !workspaceId ? "workspace" : (requested ?? "invite");
  const [invites, setInvites] = useState<Record<string, CreatedInvitation[]>>({});
  const [answer, setAnswer] = useState<Answer>({ source: null, detail: "" });
  const { data: workspaces, error, refetch } = useListWorkspaces();
  const workspace = workspaces?.find((w) => w.id === workspaceId);

  // Checked on arrival, with a fresh list: someone who already has a workspace
  // can't start over, and a workspace in the URL must be one of their own.
  useEffect(() => {
    let active = true;
    refetch().then(({ data, isError }) => {
      if (!active || isError || !data) return;
      const allowed = workspaceId ? data.some((w) => w.id === workspaceId) : data.length === 0;
      if (!allowed) router.replace("/w");
    });
    return () => {
      active = false;
    };
  }, [workspaceId, refetch, router]);

  if (error) {
    return (
      <div className="flex flex-col items-center gap-3 text-center">
        <p className="text-base text-destructive">{errorMessage(error)}</p>
        <Button variant="outline" onClick={() => refetch()}>
          Try again
        </Button>
      </div>
    );
  }

  const ready = workspaceId ? !!workspace : workspaces?.length === 0;

  return (
    <div className="flex w-full max-w-md flex-col items-center gap-6 sm:gap-8">
      <StepArt step={step} />
      {!ready && <Skeleton className="h-52 w-full rounded-xl" />}
      {ready && !workspace && <CreateWorkspaceStep />}
      {ready && workspace && step === "workspace" && <RenameWorkspaceStep workspace={workspace} />}
      {ready && workspace && step === "invite" && (
        <InviteStep
          workspace={workspace}
          created={invites[workspace.id] ?? []}
          onCreated={(inv) => setInvites((all) => ({ ...all, [workspace.id]: [...(all[workspace.id] ?? []), inv] }))}
        />
      )}
      {ready && workspace && step === "source" && (
        <SourceStep workspaceId={workspace.id} answer={answer} onAnswer={setAnswer} />
      )}
      <StepDots current={step} />
    </div>
  );
}
