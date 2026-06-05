import { fetchMatches } from "@/lib/api";
import { MatchCard } from "@/components/match-card";

export const revalidate = 30;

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
      <h1 className="text-frost text-xl font-semibold mb-4">
        {live.length > 0 ? `${live.length} ao vivo` : "Hoje"}
      </h1>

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
