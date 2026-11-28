import type { Metadata } from "next";
import { Geist_Mono, IBM_Plex_Sans_Thai, Manrope } from "next/font/google";
import "./globals.css";
import { Toaster } from "@/components/ui/sonner";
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

export const metadata: Metadata = {
  title: "Rentique",
  description: "Manage properties, rooms and your LINE chatbot",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="th" className={`${latin.variable} ${thai.variable} ${mono.variable} h-full antialiased`}>
      <body className="min-h-full flex flex-col">
        <Providers>{children}</Providers>
        <Toaster position="top-center" theme="light" />
      </body>
    </html>
  );
}
