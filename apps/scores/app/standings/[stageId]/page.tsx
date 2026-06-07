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

// ─── Zone grouping ────────────────────────────────────────────────────────────

type ZoneGroup = {
  color: string | null;
  name: string | null;
  rows: Standing[];
};

function groupByZone(standings: Standing[]): ZoneGroup[] {
  const groups: ZoneGroup[] = [];
  for (const s of standings) {
    const color = s.zone_color ?? null;
    const name  = s.zone_name  ?? null;
    const last  = groups[groups.length - 1];
    if (last && last.color === color) {
      last.rows.push(s);
    } else {
      groups.push({ color, name, rows: [s] });
    }
  }
  return groups;
}

// ─── Components ───────────────────────────────────────────────────────────────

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

function ZoneRow({
  s,
  rank,
  color,
  isFirst,
  isLast,
}: {
  s: Standing;
  rank: number;
  color: string | null;
  isFirst: boolean;
  isLast: boolean;
}) {
  const primary = (s.team?.colors as { primary?: string } | undefined)?.primary ?? "#555";

  // Inline style on <tr>: proven to work with border-collapse collapse.
  // Left border = zone indicator. Top/bottom borders = group boundaries.
  // Background tint = subtle zone color fill.
  // --zone-color CSS var = used by the sweep keyframe animation in globals.css.
  const rowStyle: React.CSSProperties = color
    ? {
        borderLeft:      `3px solid ${color}`,
        borderTop:    isFirst ? `1px solid ${color}55` : undefined,
        borderBottom: isLast  ? `1px solid ${color}55` : undefined,
        backgroundColor: `${color}11`,   // ~7% opacity via hex alpha
        "--zone-color": color,
      } as React.CSSProperties
    : { borderLeft: "3px solid transparent" };

  const sc = "px-2 py-3 text-center tabular-nums text-sm text-frost/70";

  return (
    <tr
      className={`border-b border-white/5 ${color ? "zone-row" : "plain-row"}`}
      style={rowStyle}
    >
      {/* Rank */}
      <td className="pl-4 pr-2 py-3 text-center text-sm text-frost/50 w-8 tabular-nums">
        {rank}
      </td>

      {/* Team */}
      <td className="px-2 py-3">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2.5 group">
          <span className="w-3 h-3 rounded-full shrink-0" style={{ backgroundColor: primary }} />
          <span className="text-frost text-sm font-medium leading-none group-hover:text-signal transition-colors">
            {s.team?.name}
          </span>
          <span className="text-frost/30 text-xs hidden sm:inline">{s.team?.abbr}</span>
        </Link>
      </td>

      {/* Points */}
      <td className="px-2 py-3 text-center tabular-nums text-sm font-bold text-frost w-9">
        {s.points}
      </td>

      <td className={sc}>{s.played}</td>
      <td className={sc}>{s.wins}</td>
      <td className={sc}>{s.draws}</td>
      <td className={sc}>{s.losses}</td>
      <td className={`${sc} hidden md:table-cell`}>{s.goals_for}</td>
      <td className={`${sc} hidden md:table-cell`}>{s.goals_against}</td>

      {/* Goal diff */}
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

// ─── Page ─────────────────────────────────────────────────────────────────────

export default async function StandingsPage({ params }: Props) {
  const { stageId } = await params;
  const standings = await fetchStandings(stageId);

  const groups = groupByZone(standings);

  // Pre-compute per-row offsets (avoids mutable state inside JSX map)
  let offset = 0;
  const groupedWithOffsets = groups.map(group => {
    const start = offset;
    offset += group.rows.length;
    return { group, start };
  });

  // Unique zones in appearance order for the legend
  const zones = Array.from(
    new Map(
      standings
        .filter(s => s.zone_color && s.zone_name)
        .map(s => [s.zone_color!, s.zone_name!])
    ).entries()
  ).map(([color, name]) => ({ color, name }));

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

      {standings.length === 0 ? (
        <div className="py-16 flex flex-col items-center gap-3 text-center">
          <p className="text-frost/40 text-sm">Classificação não calculada para esta temporada.</p>
          <p className="text-frost/25 text-xs max-w-xs leading-relaxed">
            Os dados de classificação são gerados automaticamente pelo worker.
            Temporadas históricas ainda não foram processadas.
          </p>
        </div>
      ) : (
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead>
              <tr className="border-b border-white/10">
                <th className="pl-4 pr-2 py-2.5 text-center text-xs text-frost/30 font-medium w-8">#</th>
                <th className="px-2 py-2.5 text-left   text-xs text-frost/30 font-medium">Time</th>
                <th className="px-2 py-2.5 text-center text-xs text-frost    font-semibold w-9">P</th>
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
              {groupedWithOffsets.flatMap(({ group, start }) =>
                group.rows.map((s, ri) => (
                  <ZoneRow
                    key={s.id}
                    s={s}
                    rank={start + ri + 1}
                    color={group.color}
                    isFirst={ri === 0}
                    isLast={ri === group.rows.length - 1}
                  />
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {/* Zone legend — names come from the DB via zone_name */}
      {zones.length > 0 && (
        <div className="flex flex-wrap gap-x-5 gap-y-2 mt-4 px-1">
          {zones.map(z => (
            <div key={z.color} className="flex items-center gap-1.5">
              <span
                className="w-0.5 h-3.5 rounded-full"
                style={{ backgroundColor: z.color }}
              />
              <span className="text-frost/40 text-xs">{z.name}</span>
            </div>
          ))}
        </div>
      )}
    </main>
  );
}
