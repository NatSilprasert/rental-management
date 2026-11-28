import { Brand } from "@/components/Brand";
import { UserMenu } from "@/features/auth/UserMenu";
import { WorkspaceGate } from "./_components/WorkspaceGate";

// Entry point after sign-in; there is no workspace list page.
export default function WorkspaceEntryPage() {
  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-20 items-center justify-between border-b bg-card px-6 lg:px-16">
        <Brand />
        <UserMenu />
      </header>
      <main className="flex flex-1 flex-col items-center justify-center px-6 py-12">
        <WorkspaceGate />
      </main>
    </div>
  );
}
