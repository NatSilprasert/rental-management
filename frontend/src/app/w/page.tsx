import { Brand } from "@/components/Brand";
import { UserMenu } from "@/features/auth/UserMenu";
import { WorkspaceList } from "./_components/WorkspaceList";

export default function WorkspacesPage() {
  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-20 items-center justify-between border-b bg-card px-6 lg:px-16">
        <Brand href="/w" />
        <UserMenu />
      </header>
      <main className="mx-auto w-full max-w-page flex-1 px-6 py-12">
        <WorkspaceList />
      </main>
    </div>
  );
}
