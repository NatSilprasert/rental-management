import type { Metadata } from "next";
import { Geist_Mono, IBM_Plex_Sans_Thai, Manrope } from "next/font/google";
import "../globals.css";
import { Toaster } from "@/components/ui/sonner";
import { LOCALES } from "@/i18n/config";
import { I18nProvider } from "@/i18n/I18nProvider";
import { getI18n } from "@/i18n/server";
import { Providers } from "./providers";

// Manrope has no Thai glyphs, so Thai text falls through to IBM Plex Sans Thai.
// adjustFontFallback is off to keep an Arial-based fallback from sitting between them.
const latin = Manrope({
  variable: "--font-latin",
  subsets: ["latin"],
  adjustFontFallback: false,
});

const thai = IBM_Plex_Sans_Thai({
  variable: "--font-thai",
  subsets: ["thai"],
  weight: ["400", "500", "600", "700"],
});

const mono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export function generateStaticParams() {
  return LOCALES.map((lang) => ({ lang }));
}

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return { title: "Rentique", description: t.meta.description };
}

export default async function RootLayout({ children }: LayoutProps<"/[lang]">) {
  const { locale } = await getI18n();

  return (
    <html lang={locale} className={`${latin.variable} ${thai.variable} ${mono.variable} h-full antialiased`}>
      <body className="min-h-full flex flex-col">
        <I18nProvider locale={locale}>
          <Providers>{children}</Providers>
          <Toaster position="top-center" theme="light" />
        </I18nProvider>
      </body>
    </html>
  );
}
