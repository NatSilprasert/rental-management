import { WorkspaceGate } from "./_components/WorkspaceGate";

// Entry point after sign-in; there is no workspace list page.
export default function WorkspaceEntryPage() {
  return <WorkspaceGate />;
}
