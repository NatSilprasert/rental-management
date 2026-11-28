import type { Metadata } from "next";
import { Brand } from "@/components/Brand";
import type { Locale } from "@/i18n/config";
import { LanguageMenu } from "@/i18n/LanguageMenu";
import { Link } from "@/i18n/navigation";
import { getI18n } from "@/i18n/server";
import { en } from "./_content/en";
import { th } from "./_content/th";
import type { PrivacyContent } from "./_content/types";

// The policy is long prose, so it lives beside this page rather than in the dictionaries.
const CONTENT: Record<Locale, PrivacyContent> = { en, th };

export async function generateMetadata(): Promise<Metadata> {
  const { locale } = await getI18n();
  const { title, description } = CONTENT[locale];
  return { title: `${title} · Rentique`, description };
}

export default async function PrivacyPage() {
  const { locale } = await getI18n();
  const content = CONTENT[locale];

  return (
    <div className="flex flex-1 flex-col">
      <header className="flex h-14 items-center justify-between gap-3 border-b bg-card px-4 sm:h-20 sm:px-6 lg:px-16">
        <Brand href="/" />
        <div className="flex items-center gap-2 sm:gap-4">
          {/* The wordmark already links home, so phones leave this out. */}
          <Link href="/" className="text-sm font-semibold text-primary hover:underline max-sm:hidden">
            {content.back}
          </Link>
          <LanguageMenu />
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl px-4 py-5 sm:px-6 sm:py-12">
        <article className="rounded-xl border bg-card px-4 py-5 sm:px-10 sm:py-8">
          <h1 className="text-2xl">{content.title}</h1>
          <p className="mt-2 text-sm text-muted-foreground">{content.lastUpdated}</p>
          <p className="mt-4 rounded-md bg-highlight px-4 py-3 text-sm text-highlight-foreground">{content.draft}</p>

          {content.sections.map((section) => (
            <section
              key={section.title}
              className="mt-8 flex flex-col gap-3 [&_a]:text-primary [&_a]:underline [&_li]:ml-5 [&_li]:list-disc [&_strong]:font-semibold [&_ul]:flex [&_ul]:flex-col [&_ul]:gap-2"
            >
              <h2 className="text-xl">{section.title}</h2>
              {section.body}
            </section>
          ))}
        </article>
      </main>
    </div>
  );
}
