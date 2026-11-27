"use client";

import { createContext, useContext } from "react";
import type { MyWorkspace, Permission } from "@/lib/api/generated/model";
import { can } from "@/lib/roles";

type WorkspaceContextValue = {
  workspace: MyWorkspace;
  can: (p: Permission) => boolean;
};

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function WorkspaceProvider({ workspace, children }: { workspace: MyWorkspace; children: React.ReactNode }) {
  return (
    <WorkspaceContext.Provider value={{ workspace, can: (p) => can(workspace.permissions, p) }}>
      {children}
    </WorkspaceContext.Provider>
  );
}

/** The current workspace and the signed-in member's permissions in it. */
export function useWorkspace() {
  const ctx = useContext(WorkspaceContext);
  if (!ctx) throw new Error("useWorkspace must be used inside /w/[wid]");
  return ctx;
}
