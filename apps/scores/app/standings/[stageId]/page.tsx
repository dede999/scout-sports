import Link from "next/link";
import type { Metadata } from "next";
import type { Standing } from "@scout/shared/types";
import { fetchStandings } from "@/lib/api";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ stageId: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { stageId } = await params;
  void stageId;
  return { title: "Classificação | Scout" };
}

function FormDot({ result }: { result: string }) {
  const color =
    result === "W" ? "bg-signal" :
    result === "D" ? "bg-frost/30" :
    "bg-alert";
  const label = result === "W" ? "V" : result === "D" ? "E" : "D";
  return (
    <span
      className={`inline-flex items-center justify-center w-5 h-5 rounded-full text-[10px] font-bold text-carbon ${color}`}
      title={label}
    >
      {label}
    </span>
  );
}

function StatCell({ value, className = "" }: { value: number; className?: string }) {
  return (
    <td className={`px-2 py-3 text-center tabular-nums text-sm text-frost/70 ${className}`}>
      {value}
    </td>
  );
}

function StandingRow({ s, rank }: { s: Standing; rank: number }) {
  const primary = (s.team?.colors as { primary?: string } | undefined)?.primary ?? "#555";
  const isZone = !!s.zone_color;

  return (
    <tr
      className="border-b border-white/5 hover:bg-white/5 transition-colors"
      style={isZone ? { borderLeft: `3px solid ${s.zone_color}` } : { borderLeft: "3px solid transparent" }}
    >
      {/* Rank */}
      <td className="pl-4 pr-2 py-3 text-center text-sm text-frost/50 w-8 tabular-nums">
        {rank}
      </td>

      {/* Team */}
      <td className="px-2 py-3">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2.5 group">
          <span
            className="w-3 h-3 rounded-full shrink-0"
            style={{ backgroundColor: primary }}
          />
          <span className="text-frost text-sm font-medium leading-none group-hover:text-signal transition-colors">
            {s.team?.name}
          </span>
          <span className="text-frost/30 text-xs hidden sm:inline">{s.team?.abbr}</span>
        </Link>
      </td>

      {/* Points — highlighted */}
      <td className="px-2 py-3 text-center tabular-nums text-sm font-bold text-frost w-9">
        {s.points}
      </td>

      <StatCell value={s.played} />
      <StatCell value={s.wins} />
      <StatCell value={s.draws} />
      <StatCell value={s.losses} />
      <StatCell value={s.goals_for} className="hidden md:table-cell" />
      <StatCell value={s.goals_against} className="hidden md:table-cell" />
      <td className={`px-2 py-3 text-center tabular-nums text-sm hidden md:table-cell ${
        s.goal_diff > 0 ? "text-signal" : s.goal_diff < 0 ? "text-alert" : "text-frost/50"
      }`}>
        {s.goal_diff > 0 ? `+${s.goal_diff}` : s.goal_diff}
      </td>

      {/* Form */}
      <td className="px-3 py-3 hidden sm:table-cell">
        <div className="flex gap-1">
          {(s.form ?? []).slice(-5).map((r, i) => (
            <FormDot key={i} result={r} />
          ))}
        </div>
      </td>
    </tr>
  );
}

const ZONE_LABELS: Record<string, string> = {
  "#00C896": "Libertadores",
  "#FACC15": "Pré-Libertadores",
  "#378ADD": "Sul-Americana",
  "#FF4D4D": "Rebaixamento",
};

export default async function StandingsPage({ params }: Props) {
  const { stageId } = await params;
  const standings = await fetchStandings(stageId);

  const zones = Array.from(
    new Map(
      standings
        .filter(s => s.zone_color)
        .map(s => [s.zone_color!, s.zone_color!])
    ).entries()
  ).map(([color]) => ({ color, label: ZONE_LABELS[color] ?? "" }));

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      {/* Header */}
      <div className="flex items-center gap-3 mb-5">
        <Link href="/" className="text-frost/40 hover:text-frost transition-colors text-sm">
          ← Hoje
        </Link>
        <div>
          <h1 className="text-frost text-xl font-semibold leading-tight">
            Brasileirão Série A
          </h1>
          <p className="text-frost/40 text-xs mt-0.5">2025 · 28ª rodada</p>
        </div>
      </div>

      {/* Table */}
      {standings.length === 0 ? (
        <p className="text-frost/40 text-sm py-8 text-center">
          Classificação indisponível.
        </p>
      ) : (
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead>
              <tr className="border-b border-white/10">
                <th className="pl-4 pr-2 py-2.5 text-center text-xs text-frost/30 font-medium w-8">#</th>
                <th className="px-2 py-2.5 text-left text-xs text-frost/30 font-medium">Time</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost font-semibold w-9">P</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">J</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">V</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">E</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">D</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium hidden md:table-cell">GP</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium hidden md:table-cell">GC</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium hidden md:table-cell">SG</th>
                <th className="px-3 py-2.5 text-center text-xs text-frost/30 font-medium hidden sm:table-cell">Forma</th>
              </tr>
            </thead>
            <tbody>
              {standings.map((s, i) => (
                <StandingRow key={s.id} s={s} rank={s.rank_overall ?? i + 1} />
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Zone legend */}
      {zones.length > 0 && (
        <div className="flex flex-wrap gap-x-5 gap-y-2 mt-4">
          {zones.map(z => (
            <div key={z.color} className="flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-sm" style={{ backgroundColor: z.color }} />
              <span className="text-frost/40 text-xs">{z.label}</span>
            </div>
          ))}
        </div>
      )}
    </main>
  );
}
