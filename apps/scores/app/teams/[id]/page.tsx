import Link from "next/link";
import type { Metadata } from "next";
import type { SeasonCompetition, TeamSeasonGroup } from "@scout/shared/types";
import { fetchTeamHistory } from "@/lib/api";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ id: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;
  void id;
  return { title: "Histórico do Time | Scout" };
}

const CUP_FINISH_COLOR: Record<string, string> = {
  "Campeão":         "text-gold",
  "Vice-campeão":    "text-frost/70",
  "Final":           "text-frost/70",
  "Semifinal":       "text-orange",
  "Quartas de Final":"text-frost/50",
  "Oitavas de Final":"text-frost/40",
  "Fase de Grupos":  "text-frost/30",
};

function finishColor(finish: string | undefined): string {
  if (!finish) return "text-frost/30";
  return CUP_FINISH_COLOR[finish] ?? "text-frost/50";
}

function StatCell({ value, bold = false }: { value: number | undefined; bold?: boolean }) {
  if (value === undefined) {
    return <td className="px-2 py-2.5 text-center text-xs text-frost/20 tabular-nums">—</td>;
  }
  return (
    <td className={`px-2 py-2.5 text-center text-xs tabular-nums ${bold ? "text-frost font-semibold" : "text-frost/60"}`}>
      {value}
    </td>
  );
}

function GoalDiffCell({ gf, gc }: { gf: number | undefined; gc: number | undefined }) {
  if (gf === undefined || gc === undefined) {
    return <td className="px-2 py-2.5 text-center text-xs text-frost/20 tabular-nums hidden md:table-cell">—</td>;
  }
  const diff = gf - gc;
  const cls = diff > 0 ? "text-signal" : diff < 0 ? "text-alert" : "text-frost/50";
  return (
    <td className={`px-2 py-2.5 text-center text-xs tabular-nums hidden md:table-cell ${cls}`}>
      {diff > 0 ? `+${diff}` : diff}
    </td>
  );
}

function CompetitionRow({ entry }: { entry: SeasonCompetition }) {
  const s = entry.basic_stats;
  const hasLeagueStats = (s.played ?? 0) > 0;

  return (
    <tr className="border-b border-white/5 hover:bg-white/5 transition-colors">
      <td className="pl-4 pr-2 py-2.5 text-xs text-frost/70 whitespace-nowrap">
        {entry.competition_name}
      </td>
      <td className={`px-2 py-2.5 text-xs font-medium whitespace-nowrap ${finishColor(entry.finish)}`}>
        {entry.finish ?? "—"}
      </td>
      <StatCell value={hasLeagueStats ? s.played : undefined} />
      <StatCell value={hasLeagueStats ? s.wins : undefined} />
      <StatCell value={hasLeagueStats ? s.draws : undefined} />
      <StatCell value={hasLeagueStats ? s.losses : undefined} />
      <StatCell value={hasLeagueStats ? s.goals_for : undefined} />
      <StatCell value={hasLeagueStats ? s.goals_against : undefined} />
      <GoalDiffCell
        gf={hasLeagueStats ? s.goals_for : undefined}
        gc={hasLeagueStats ? s.goals_against : undefined}
      />
      <StatCell value={hasLeagueStats ? s.points : undefined} bold={hasLeagueStats} />
    </tr>
  );
}

function SeasonSection({ group }: { group: TeamSeasonGroup }) {
  return (
    <>
      <tr className="bg-slate/50">
        <td colSpan={10} className="pl-4 py-2 text-xs font-semibold text-frost/50 tracking-widest uppercase">
          {group.season}
        </td>
      </tr>
      {group.entries.map(e => (
        <CompetitionRow key={e.competition_id} entry={e} />
      ))}
    </>
  );
}

export default async function TeamPage({ params }: Props) {
  const { id } = await params;
  const data = await fetchTeamHistory(id);

  if (!data) {
    return (
      <main className="max-w-3xl mx-auto px-4 py-6">
        <Link href="/" className="text-frost/40 hover:text-frost text-sm transition-colors">← Hoje</Link>
        <p className="text-frost/40 text-sm py-8 text-center mt-6">Time não encontrado.</p>
      </main>
    );
  }

  const { team, history } = data;
  const primary = (team.colors as { primary?: string } | undefined)?.primary ?? "#555";

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      {/* Header */}
      <div className="flex items-center gap-3 mb-6">
        <Link href="/" className="text-frost/40 hover:text-frost transition-colors text-sm">
          ← Hoje
        </Link>
        <span className="w-px h-4 bg-white/10" />
        <div className="flex items-center gap-3">
          <span className="w-4 h-4 rounded-full shrink-0" style={{ backgroundColor: primary }} />
          <div>
            <h1 className="text-frost text-xl font-semibold leading-tight">{team.name}</h1>
            <p className="text-frost/40 text-xs mt-0.5">Futebol · Brasil</p>
          </div>
        </div>
      </div>

      {/* History table */}
      {history.length === 0 ? (
        <p className="text-frost/40 text-sm py-8 text-center">
          Nenhum histórico disponível.
        </p>
      ) : (
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead>
              <tr className="border-b border-white/10">
                <th className="pl-4 pr-2 py-2.5 text-left text-xs text-frost/30 font-medium">Competição</th>
                <th className="px-2 py-2.5 text-left text-xs text-frost/30 font-medium">Resultado</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">J</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">V</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">E</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">D</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">GP</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">GC</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium hidden md:table-cell">SG</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost font-semibold">PTS</th>
              </tr>
            </thead>
            <tbody>
              {history.map(g => (
                <SeasonSection key={g.season} group={g} />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </main>
  );
}
