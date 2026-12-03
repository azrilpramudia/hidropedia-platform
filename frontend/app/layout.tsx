import type { Metadata } from "next";
import { SiteFooter } from "@/components/layout/site-footer";
import { SiteHeader } from "@/components/layout/site-header";
import { getSiteUrl } from "@/lib/seo/site-url";
import "./globals.css";

export const metadata: Metadata = {
  metadataBase: getSiteUrl(),
  title: {
    default: "Hidropedia — Belajar Pertanian Modern",
    template: "%s | Hidropedia",
  },
  description:
    "Belajar hidroponik dan pertanian modern lewat panduan praktis yang mudah dipahami.",
  openGraph: {
    title: "Hidropedia — Belajar Pertanian Modern",
    description:
      "Belajar hidroponik dan pertanian modern lewat panduan praktis yang mudah dipahami.",
    siteName: "Hidropedia",
    locale: "id_ID",
    type: "website",
  },
  twitter: {
    card: "summary",
    title: "Hidropedia — Belajar Pertanian Modern",
    description:
      "Belajar hidroponik dan pertanian modern lewat panduan praktis yang mudah dipahami.",
  },
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="id" suppressHydrationWarning>
      <body className="flex min-h-screen flex-col bg-background font-sans text-foreground antialiased dark:bg-dark-background dark:text-dark-foreground">
        <a
          className="sr-only focus:not-sr-only focus:fixed focus:left-2 focus:top-2 focus:z-50 focus:rounded-button focus:bg-primary focus:px-3 focus:py-2 focus:text-white"
          href="#konten-utama"
        >
          Lewati ke konten
        </a>
        <SiteHeader />
        <main className="flex-1" id="konten-utama">
          {children}
        </main>
        <SiteFooter />
      </body>
    </html>
  );
}
