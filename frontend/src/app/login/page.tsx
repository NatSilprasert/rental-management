import { Suspense } from "react";
import { LoginCard } from "./_components/LoginCard";

export default function LoginPage() {
  return (
    <main className="flex flex-1 items-center justify-center p-6">
      <Suspense>
        <LoginCard />
      </Suspense>
    </main>
  );
}
