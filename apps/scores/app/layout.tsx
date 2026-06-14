import type { Metadata } from "next";
import { Inter } from "next/font/google";
import Script from "next/script";
import { Suspense } from "react";
import { getUser } from "@/lib/auth";
import { NavbarServer } from "@/components/navbar-server";
import "@/app/globals.css";

const inter = Inter({ subsets: ["latin"], variable: "--font-sans", display: "swap" });

export const metadata: Metadata = {
  title: { template: "%s | Scout", default: "Scout — Dados esportivos ao vivo" },
  description: "Placar ao vivo, histórico completo e odds integradas para todos os esportes.",
  metadataBase: new URL(process.env.NEXT_PUBLIC_SCORES_URL ?? "https://scores.scout.app"),
};

async function AdsInjector() {
  const user = await getUser();
  const showAds = !user || user.subscription_tier === "free";
  if (!showAds || !process.env.NEXT_PUBLIC_ADSENSE_CLIENT_ID) return null;
  return (
    <Script
      src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"
      data-ad-client={process.env.NEXT_PUBLIC_ADSENSE_CLIENT_ID}
      strategy="afterInteractive"
    />
  );
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR" className={inter.variable}>
      <body className="bg-carbon text-frost antialiased" suppressHydrationWarning>
        <Suspense>
          <AdsInjector />
        </Suspense>
        <Suspense fallback={<div className="h-12 border-b border-white/5 bg-carbon" />}>
          <NavbarServer />
        </Suspense>
        {children}
      </body>
    </html>
  );
}
