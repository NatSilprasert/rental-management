import { redirect } from "next/navigation";
import { withLocale } from "@/i18n/config";
import { getI18n } from "@/i18n/server";

export default async function Home() {
  const { locale } = await getI18n();
  redirect(withLocale(locale, "/w"));
}
