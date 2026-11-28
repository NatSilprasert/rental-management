import { Suspense } from "react";
import { Brand } from "@/components/Brand";
import { LoginForm } from "./_components/LoginForm";
import { ShowcasePanel } from "./_components/ShowcasePanel";

export default function LoginPage() {
  return (
    <main data-type="fixed" className="grid flex-1 bg-card lg:grid-cols-2">
      <section className="flex flex-col items-center justify-center px-6 py-12">
        <div className="flex w-full max-w-104 flex-col items-center md:items-start">
          <Brand className="self-center md:self-start text-xl md:text-3xl" />
          <h1 className="mt-4 text-2xl tracking-tight sm:text-[34px] sm:leading-12">Log in to your account.</h1>
          <p className="mt-2 mb-8 text-sm md:text-base text-muted-foreground">Continue with your Google account to log in.</p>
          <Suspense fallback={<div className="h-32" />}>
            <LoginForm />
          </Suspense>
        </div>
      </section>
      <ShowcasePanel />
    </main>
  );
}
