import { getI18n } from "@/i18n/server";
import { DashboardArt } from "./DashboardArt";

/** Decorative right-hand half of the sign-in page (desktop only). */
export async function ShowcasePanel() {
  const { t } = await getI18n();

  return (
    <aside className="relative my-4 mr-4 hidden flex-col items-center justify-center gap-8 overflow-hidden rounded-3xl bg-primary p-8 text-primary-foreground lg:flex">
      {/* background tiles */}
      <div aria-hidden>
        <span className="absolute -top-10 -left-8 size-28 rotate-12 rounded-3xl border border-primary-foreground/15" />
        <span className="absolute top-24 left-24 size-10 rotate-12 rounded-xl bg-primary-foreground/5" />
        <span className="absolute top-40 left-36 size-16 rotate-12 rounded-2xl bg-primary-foreground/5" />
        <span className="absolute -top-6 right-6 size-24 rotate-12 rounded-3xl bg-primary-foreground/5" />
        <span className="absolute -bottom-10 left-6 size-36 rotate-12 rounded-3xl bg-primary-foreground/5" />
        <span className="absolute -bottom-14 left-0 size-32 rotate-12 rounded-3xl border border-primary-foreground/15" />
        <span className="absolute -right-16 -bottom-12 size-56 rotate-12 rounded-[48px] border border-primary-foreground/15" />
      </div>

      <DashboardArt art={t.art} className="relative h-auto max-h-[55vh] w-full max-w-140" />

      <div className="relative flex max-w-md flex-col gap-2 text-center">
        <h2 className="text-[28px] leading-10 text-balance">{t.login.showcaseTitle}</h2>
        <p className="text-lg text-balance">{t.login.showcaseText}</p>
      </div>
    </aside>
  );
}
