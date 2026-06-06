import Link from "next/link";
import { fetchMatches } from "@/lib/api";
import { MatchCard } from "@/components/match-card";

const BRASILEIRAO_STAGE_ID = "c0000000-0000-0000-0000-000000000001";

export default async function HomePage() {
  const [live, today] = await Promise.all([
    fetchMatches({ status: "live" }),
    fetchMatches({ today: true, limit: 100 }),
  ]);

  // Live first, then remaining today (dedup)
  const liveIds = new Set(live.map(m => m.id));
  const matches = [...live, ...today.filter(m => !liveIds.has(m.id))];

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      <div className="flex items-center justify-between mb-4">
        <h1 className="text-frost text-xl font-semibold">
          {live.length > 0 ? `${live.length} ao vivo` : "Hoje"}
        </h1>
        <Link
          href={`/standings/${BRASILEIRAO_STAGE_ID}`}
          className="text-frost/40 hover:text-signal text-sm transition-colors"
        >
          Classificação →
        </Link>
      </div>

      {matches.length === 0 ? (
        <p className="text-frost/40 text-sm py-8 text-center">
          Nenhuma partida hoje.
        </p>
      ) : (
        <div>
          {matches.map(m => (
            <MatchCard key={m.id} match={m} />
          ))}
        </div>
      )}
    </main>
  );
}
