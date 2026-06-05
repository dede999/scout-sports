import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "@/app/globals.css";

const inter = Inter({ subsets: ["latin"], variable: "--font-sans", display: "swap" });

export const metadata: Metadata = {
  title: { template: "%s | Scout Fantasy", default: "Scout Fantasy" },
  description: "Fantasy sports ao vivo — draft, roster e pontuação em tempo real.",
  metadataBase: new URL(process.env.NEXT_PUBLIC_FANTASY_URL ?? "https://fantasy.scout.app"),
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR" className={inter.variable}>
      <body className="bg-carbon text-frost antialiased">{children}</body>
    </html>
  );
}
