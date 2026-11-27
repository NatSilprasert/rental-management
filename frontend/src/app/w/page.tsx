import { UserMenu } from "@/features/auth/UserMenu";
import { WorkspaceList } from "./_components/WorkspaceList";

export default function WorkspacesPage() {
  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-14 items-center justify-between border-b px-6">
        <span className="font-semibold">Rental Management</span>
        <UserMenu />
      </header>
      <main className="mx-auto w-full max-w-3xl flex-1 px-6 py-10">
        <WorkspaceList />
      </main>
    </div>
  );
}
