import Link from "next/link";
import type { Metadata } from "next";
import { fetchStandings } from "@/lib/api";
import { StandingsTable } from "@/components/standings-table";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ stageId: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  void (await params);
  return { title: "Classificação | Scout" };
}

export default async function StandingsPage({ params }: Props) {
  const { stageId } = await params;
  const standings = await fetchStandings(stageId);

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      <div className="flex items-center gap-3 mb-5">
        <Link href="/" className="text-frost/40 hover:text-frost transition-colors text-sm">
          ← Início
        </Link>
        <h1 className="text-frost text-xl font-semibold leading-tight">Classificação</h1>
      </div>
      <StandingsTable standings={standings} />
    </main>
  );
}
