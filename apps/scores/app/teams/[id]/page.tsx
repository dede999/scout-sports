import Link from "next/link";
import type { Metadata } from "next";
import type { SeasonCompetition, TeamSeasonGroup } from "@scout/shared/types";
import { fetchTeamHistory } from "@/lib/api";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ id: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;
  const data = await fetchTeamHistory(id);
  if (!data) return { title: "Time | Scout" };
  return { title: `${data.team.name} — Histórico | Scout` };
}

// ─── Color helpers ────────────────────────────────────────────────────────────

function getLuminance(hex: string): number {
  const c = hex.replace("#", "");
  const r = parseInt(c.slice(0, 2), 16) / 255;
  const g = parseInt(c.slice(2, 4), 16) / 255;
  const b = parseInt(c.slice(4, 6), 16) / 255;
  const toLinear = (x: number) => x <= 0.03928 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4);
  return 0.2126 * toLinear(r) + 0.7152 * toLinear(g) + 0.0722 * toLinear(b);
}

function ambientColor(primary: string, secondary: string): string {
  return getLuminance(primary) < 0.08 ? secondary : primary;
}

// ─── Computed team stats ──────────────────────────────────────────────────────

type HeroStats = {
  seasons: number;
  titles: number;
  bestPts: number;
  bestPtsSeason: number;
  avgPts: number;
  serieASeasons: number;
  ptsByYear: { season: number; pts: number }[];
};

// Primary league = tier-1 competition with most seasons in history
function primaryLeagueSlug(history: TeamSeasonGroup[]): string {
  const counts: Record<string, number> = {};
  for (const g of history) {
    for (const e of g.entries) {
      if (e.is_league) counts[e.competition_slug] = (counts[e.competition_slug] ?? 0) + 1;
    }
  }
  return Object.entries(counts).sort((a, b) => b[1] - a[1])[0]?.[0] ?? "brasileirao-serie-a";
}

function primaryLeagueName(history: TeamSeasonGroup[]): string {
  const slug = primaryLeagueSlug(history);
  for (const g of history) {
    const e = g.entries.find(e => e.competition_slug === slug);
    if (e) return e.competition_name;
  }
  return "";
}

function computeHeroStats(history: TeamSeasonGroup[]): HeroStats {
  const slug = primaryLeagueSlug(history);
  const serieA = history.flatMap(g =>
    g.entries
      .filter(e => e.competition_slug === slug)
      .map(e => ({ season: g.season, e }))
  );

  const titles = serieA.filter(({ e }) => e.finish === "Campeão").length;
  const ptsByYear = serieA
    .map(({ season, e }) => ({ season, pts: (e.basic_stats.points as number | undefined) ?? 0 }))
    .sort((a, b) => a.season - b.season);

  const best = ptsByYear.reduce((acc, x) => x.pts > acc.pts ? x : acc, { season: 0, pts: 0 });
  const avg = ptsByYear.length > 0 ? ptsByYear.reduce((s, x) => s + x.pts, 0) / ptsByYear.length : 0;

  return {
    seasons: history.length,
    titles,
    bestPts: best.pts,
    bestPtsSeason: best.season,
    avgPts: Math.round(avg * 10) / 10,
    serieASeasons: serieA.length,
    ptsByYear,
  };
}

// ─── Points sparkline (SVG, no library) ──────────────────────────────────────

function PointsSparkline({ values }: { values: { season: number; pts: number }[] }) {
  if (values.length < 2) return null;
  const W = 100, H = 28;
  const max = Math.max(...values.map(v => v.pts));
  const min = Math.min(...values.map(v => v.pts));
  const range = max - min || 1;
  const stepX = W / (values.length - 1);

  const points = values.map((v, i) => ({
    x: i * stepX,
    y: H - ((v.pts - min) / range) * (H - 4) - 2,
  }));

  const path = points.map((p, i) => `${i === 0 ? "M" : "L"}${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");

  const last = points[points.length - 1];

  return (
    <svg width={W} height={H} className="overflow-visible" aria-hidden>
      <path d={path} fill="none" stroke="#1C2730" strokeWidth="1.5" />
      <path d={path} fill="none" stroke="#00C896" strokeWidth="1.5" opacity="0.7" />
      <circle cx={last.x} cy={last.y} r="2.5" fill="#00C896" />
    </svg>
  );
}

// ─── Hero banner ──────────────────────────────────────────────────────────────

function StatPill({ label, value, sub }: { label: string; value: string | number; sub?: string }) {
  return (
    <div className="flex flex-col items-center px-4 py-3 min-w-[72px]">
      <span className="text-frost text-2xl font-semibold tabular-nums tracking-tight leading-none">
        {value}
      </span>
      <span className="text-frost/35 text-[10px] uppercase tracking-wider mt-1 font-medium leading-none">
        {label}
      </span>
      {sub && (
        <span className="text-frost/20 text-[10px] mt-0.5 leading-none">{sub}</span>
      )}
    </div>
  );
}

// ─── Finish coloring ──────────────────────────────────────────────────────────

const CUP_FINISH_COLOR: Record<string, string> = {
  "Campeão":          "text-gold",
  "Vice-campeão":     "text-frost/70",
  "Final":            "text-frost/70",
  "Semifinal":        "text-orange",
  "Quartas de Final": "text-frost/50",
  "Oitavas de Final": "text-frost/40",
  "Fase de Grupos":   "text-frost/30",
};

function finishColor(finish: string | undefined): string {
  if (!finish) return "text-frost/30";
  return CUP_FINISH_COLOR[finish] ?? "text-frost/50";
}

// ─── Table cells ──────────────────────────────────────────────────────────────

function StatCell({ value, bold = false }: { value: number | undefined; bold?: boolean }) {
  if (value === undefined) {
    return <td className="px-2 py-3 text-center text-xs text-frost/20 tabular-nums">—</td>;
  }
  return (
    <td className={`px-2 py-3 text-center text-xs tabular-nums ${bold ? "text-frost font-semibold" : "text-frost/60"}`}>
      {value}
    </td>
  );
}

function GoalDiffCell({ gf, gc }: { gf: number | undefined; gc: number | undefined }) {
  if (gf === undefined || gc === undefined) {
    return <td className="px-2 py-3 text-center text-xs text-frost/20 tabular-nums hidden md:table-cell">—</td>;
  }
  const diff = gf - gc;
  const cls = diff > 0 ? "text-signal" : diff < 0 ? "text-alert" : "text-frost/50";
  return (
    <td className={`px-2 py-3 text-center text-xs tabular-nums hidden md:table-cell ${cls}`}>
      {diff > 0 ? `+${diff}` : diff}
    </td>
  );
}

// ─── Table rows ───────────────────────────────────────────────────────────────

function CompetitionRow({ entry, season }: { entry: SeasonCompetition; season: number }) {
  const s = entry.basic_stats;
  // Only show league stats (J/V/E/D/GP/GC/SG/PTS) for competitions with standings.
  // Cup/knockout competitions show finish stage only.
  const showStats = entry.is_league && (s.played ?? 0) > 0;

  return (
    <tr className="border-b border-white/5 hover:bg-white/[0.03] transition-colors">
      <td className="pl-4 pr-2 py-3 text-xs whitespace-nowrap">
        <Link
          href={`/competitions/${entry.competition_slug}/${season}`}
          className="text-frost/70 hover:text-signal transition-colors"
        >
          {entry.competition_name}
        </Link>
      </td>
      <td className={`px-2 py-3 text-xs font-medium whitespace-nowrap ${finishColor(entry.finish)}`}>
        {entry.finish ?? "—"}
      </td>
      <StatCell value={showStats ? s.played : undefined} />
      <StatCell value={showStats ? s.wins : undefined} />
      <StatCell value={showStats ? s.draws : undefined} />
      <StatCell value={showStats ? s.losses : undefined} />
      <StatCell value={showStats ? s.goals_for : undefined} />
      <StatCell value={showStats ? s.goals_against : undefined} />
      <GoalDiffCell
        gf={showStats ? s.goals_for : undefined}
        gc={showStats ? s.goals_against : undefined}
      />
      <StatCell value={showStats ? s.points : undefined} bold={showStats} />
    </tr>
  );
}

function SeasonSection({ group }: { group: TeamSeasonGroup }) {
  return (
    <>
      <tr className="bg-slate/50">
        <td colSpan={10} className="pl-4 py-3 text-xs font-semibold text-frost/50 tracking-widest uppercase">
          {group.season}
        </td>
      </tr>
      {group.entries.map(e => (
        <CompetitionRow key={e.competition_id} entry={e} season={group.season} />
      ))}
    </>
  );
}

// ─── Page ─────────────────────────────────────────────────────────────────────

export default async function TeamPage({ params }: Props) {
  const { id } = await params;
  const data = await fetchTeamHistory(id);

  if (!data) {
    return (
      <main className="max-w-5xl mx-auto px-4 py-6">
        <Link href="/" className="text-frost/40 hover:text-frost text-sm transition-colors">← Hoje</Link>
        <p className="text-frost/40 text-sm py-16 text-center mt-6">Time não encontrado.</p>
      </main>
    );
  }

  const { team, history, sport_name } = data;
  const primary   = (team.colors as { primary?: string }  | undefined)?.primary   ?? "#6B7280";
  const secondary = (team.colors as { secondary?: string } | undefined)?.secondary ?? "#E8EAF0";
  const accent    = ambientColor(primary, secondary);
  const stats     = computeHeroStats(history);
  const leagueName = primaryLeagueName(history);

  return (
    <main className="max-w-5xl mx-auto px-4 pb-10">

      {/* Ambient identity hero ------------------------------------------------ */}
      <div
        className="relative -mx-4 px-4 pt-8 pb-6 mb-6 overflow-hidden"
        style={{
          background: `radial-gradient(ellipse 70% 180px at 40% -20px, ${accent}28, transparent 70%)`,
        }}
      >
        {/* Breadcrumb */}
        <div className="flex items-center gap-2 text-frost/35 text-xs mb-5">
          <Link href="/" className="hover:text-frost transition-colors">Início</Link>
          <span>/</span>
          <span className="text-frost/50">{team.name.trim()}</span>
        </div>

        {/* Team identity */}
        <div className="flex items-end justify-between gap-4 flex-wrap">
          <div className="flex items-center gap-3">
            <span
              className="w-10 h-10 rounded-xl shrink-0 flex items-center justify-center text-sm font-bold"
              style={{ backgroundColor: primary, color: secondary }}
            >
              {team.abbr?.trim().slice(0, 3) ?? "??"}
            </span>
            <div>
              <h1 className="text-frost text-2xl font-bold leading-tight tracking-tight">
                {team.name.trim()}
              </h1>
              <p className="text-frost/35 text-xs mt-0.5">
                {sport_name}{leagueName ? ` · ${leagueName}` : ""}
              </p>
            </div>
          </div>

          {/* Sparkline */}
          {stats.ptsByYear.length >= 3 && (
            <div className="flex flex-col items-end gap-1 pb-1">
              <PointsSparkline values={stats.ptsByYear.slice(-10)} />
              <span className="text-frost/20 text-[10px]">pontos / temporada (série A)</span>
            </div>
          )}
        </div>

        {/* Data Hero Stats ---------------------------------------------------- */}
        {stats.serieASeasons > 0 && (
          <div className="mt-5 flex flex-wrap gap-0 divide-x divide-white/[0.06]"
               style={{ borderTop: `1px solid ${accent}20`, borderBottom: `1px solid ${accent}20` }}>
            <StatPill label="Temporadas" value={stats.serieASeasons} />
            {stats.titles > 0 && (
              <StatPill label="Títulos" value={stats.titles} />
            )}
            <StatPill
              label="Melhor"
              value={`${stats.bestPts} pts`}
              sub={stats.bestPtsSeason > 0 ? String(stats.bestPtsSeason) : undefined}
            />
            <StatPill label="Média" value={`${stats.avgPts} pts`} />
          </div>
        )}
      </div>

      {/* History table -------------------------------------------------------- */}
      {history.length === 0 ? (
        <div className="py-16 text-center">
          <p className="text-frost/30 text-sm">Nenhum histórico disponível.</p>
        </div>
      ) : (
        <div className="lg:grid lg:grid-cols-[1fr_220px] lg:gap-6 items-start">

          {/* Main table */}
          <div className="bg-ink rounded-xl overflow-hidden">
            <table className="w-full border-collapse">
              <thead>
                <tr className="border-b border-white/10">
                  <th className="pl-4 pr-2 py-3 text-left text-xs text-frost/30 font-medium">Competição</th>
                  <th className="px-2 py-3 text-left text-xs text-frost/30 font-medium">Resultado</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">J</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">V</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">E</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">D</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">GP</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium">GC</th>
                  <th className="px-2 py-3 text-center text-xs text-frost/30 font-medium hidden md:table-cell">SG</th>
                  <th className="px-2 py-3 text-center text-xs text-frost font-semibold">PTS</th>
                </tr>
              </thead>
              <tbody>
                {history.map(g => (
                  <SeasonSection key={g.season} group={g} />
                ))}
              </tbody>
            </table>
          </div>

          {/* Sidebar — W/D/L ratio + extra context */}
          {stats.serieASeasons > 0 && (() => {
            const totals = stats.ptsByYear.reduce(
              (acc, { season }) => {
                const entry = history
                  .find(g => g.season === season)?.entries
                  .find(e => e.competition_slug === "brasileirao-serie-a");
                if (!entry) return acc;
                return {
                  w: acc.w + ((entry.basic_stats.wins as number | undefined) ?? 0),
                  d: acc.d + ((entry.basic_stats.draws as number | undefined) ?? 0),
                  l: acc.l + ((entry.basic_stats.losses as number | undefined) ?? 0),
                };
              },
              { w: 0, d: 0, l: 0 }
            );
            const total = totals.w + totals.d + totals.l || 1;
            const pctW = (totals.w / total) * 100;
            const pctD = (totals.d / total) * 100;
            const pctL = (totals.l / total) * 100;

            return (
              <div className="hidden lg:flex flex-col gap-4 mt-0">
                <div className="bg-ink rounded-xl p-4">
                  <p className="text-frost/35 text-[10px] uppercase tracking-wider font-semibold mb-3">
                    Aproveitamento histórico (série A)
                  </p>
                  {/* Stacked bar */}
                  <div className="flex rounded-full overflow-hidden h-2 mb-3">
                    <div className="bg-signal" style={{ width: `${pctW.toFixed(1)}%` }} />
                    <div className="bg-white/20" style={{ width: `${pctD.toFixed(1)}%` }} />
                    <div className="bg-alert/60" style={{ width: `${pctL.toFixed(1)}%` }} />
                  </div>
                  <div className="flex justify-between text-xs text-frost/50">
                    <span><span className="text-signal font-semibold">{pctW.toFixed(0)}%</span> V</span>
                    <span>{pctD.toFixed(0)}% E</span>
                    <span><span className="text-alert/80 font-semibold">{pctL.toFixed(0)}%</span> D</span>
                  </div>
                  <div className="mt-3 pt-3 border-t border-white/5 grid grid-cols-3 gap-1 text-center">
                    <div>
                      <p className="text-frost text-base font-semibold tabular-nums">{totals.w}</p>
                      <p className="text-frost/25 text-[10px]">vitórias</p>
                    </div>
                    <div>
                      <p className="text-frost text-base font-semibold tabular-nums">{totals.d}</p>
                      <p className="text-frost/25 text-[10px]">empates</p>
                    </div>
                    <div>
                      <p className="text-frost text-base font-semibold tabular-nums">{totals.l}</p>
                      <p className="text-frost/25 text-[10px]">derrotas</p>
                    </div>
                  </div>
                </div>

                {stats.ptsByYear.length >= 3 && (
                  <div className="bg-ink rounded-xl p-4">
                    <p className="text-frost/35 text-[10px] uppercase tracking-wider font-semibold mb-3">
                      Evolução de pontos
                    </p>
                    <div className="flex items-end gap-1">
                      {stats.ptsByYear.slice(-10).map(({ season, pts }) => {
                        const maxPts = Math.max(...stats.ptsByYear.map(v => v.pts));
                        const h = Math.max(4, (pts / maxPts) * 48);
                        const isLast = season === stats.ptsByYear[stats.ptsByYear.length - 1].season;
                        return (
                          <div key={season} className="flex-1 flex flex-col items-center gap-1 group" title={`${season}: ${pts} pts`}>
                            <div
                              className={`w-full rounded-sm transition-colors ${isLast ? "bg-signal" : "bg-slate group-hover:bg-signal/40"}`}
                              style={{ height: `${h}px` }}
                            />
                            <span className="text-[9px] text-frost/20 group-hover:text-frost/40 transition-colors">
                              {String(season).slice(2)}
                            </span>
                          </div>
                        );
                      })}
                    </div>
                  </div>
                )}
              </div>
            );
          })()}
        </div>
      )}
    </main>
  );
}
