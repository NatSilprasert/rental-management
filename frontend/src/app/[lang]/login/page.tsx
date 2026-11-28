import { Suspense } from "react";
import { Brand } from "@/components/Brand";
import { LanguageMenu } from "@/i18n/LanguageMenu";
import { getI18n } from "@/i18n/server";
import { LoginForm } from "./_components/LoginForm";
import { ShowcasePanel } from "./_components/ShowcasePanel";

export default async function LoginPage() {
  const { t } = await getI18n();

  return (
    <main data-type="fixed" className="grid flex-1 bg-card lg:grid-cols-2">
      <section className="relative flex flex-col items-center justify-center px-6 py-16">
        <LanguageMenu align="center" className="absolute inset-x-0 top-4 mx-auto w-fit" />
        <div className="flex w-full max-w-104 flex-col items-center md:items-start">
          <Brand className="self-center md:self-start text-xl md:text-3xl" />
          <h1 className="mt-4 text-2xl tracking-tight sm:text-[34px] sm:leading-12">{t.login.title}</h1>
          <p className="mt-2 mb-8 text-sm md:text-base text-muted-foreground">{t.login.subtitle}</p>
          <Suspense fallback={<div className="h-32" />}>
            <LoginForm />
          </Suspense>
        </div>
      </section>
      <ShowcasePanel />
    </main>
  );
}
