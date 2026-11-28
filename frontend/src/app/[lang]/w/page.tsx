import { Brand } from "@/components/Brand";
import { UserMenu } from "@/features/auth/UserMenu";
import { LanguageMenu } from "@/i18n/LanguageMenu";
import { WorkspaceGate } from "./_components/WorkspaceGate";

// Entry point after sign-in; there is no workspace list page.
export default function WorkspaceEntryPage() {
  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-14 items-center justify-between border-b bg-card px-4 sm:h-20 sm:px-6 lg:px-16">
        <Brand />
        <div className="flex items-center gap-2 md:gap-3">
          <LanguageMenu variant="outline" compact />
          <UserMenu />
        </div>
      </header>
      <main className="flex flex-1 flex-col items-center justify-center px-4 py-6 sm:px-6 sm:py-12">
        <WorkspaceGate />
      </main>
    </div>
  );
}
