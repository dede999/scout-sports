"use client";

import Link from "next/link";
import type { Standing } from "@scout/shared/types";

// ─── Zone grouping ────────────────────────────────────────────────────────────

type ZoneGroup = { color: string | null; name: string | null; rows: Standing[] };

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

// ─── Sub-components ───────────────────────────────────────────────────────────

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
  s, rank, color, isFirst, isLast,
}: {
  s: Standing; rank: number; color: string | null; isFirst: boolean; isLast: boolean;
}) {
  const primary = (s.team?.colors as { primary?: string } | undefined)?.primary ?? "#555";

  const rowStyle: React.CSSProperties = color
    ? {
        borderLeft:   `3px solid ${color}`,
        borderTop:    isFirst ? `1px solid ${color}55` : undefined,
        borderBottom: isLast  ? `1px solid ${color}55` : undefined,
        backgroundColor: `${color}11`,
        "--zone-color": color,
      } as React.CSSProperties
    : { borderLeft: "3px solid transparent" };

  const sc = "px-2 py-2.5 text-center tabular-nums text-sm text-frost/70";

  return (
    <tr
      className={`border-b border-white/5 ${color ? "zone-row" : "plain-row"}`}
      style={rowStyle}
    >
      <td className="pl-4 pr-2 py-2.5 text-center text-sm text-frost/50 w-8 tabular-nums">
        {rank}
      </td>
      <td className="px-2 py-2.5">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2.5 group">
          <span className="w-3 h-3 rounded-full shrink-0" style={{ backgroundColor: primary }} />
          <span className="text-frost text-sm font-medium leading-none group-hover:text-signal transition-colors truncate">
            {s.team?.name}
          </span>
          <span className="text-frost/30 text-xs hidden lg:inline shrink-0">{s.team?.abbr}</span>
        </Link>
      </td>
      <td className="px-2 py-2.5 text-center tabular-nums text-sm font-bold text-frost w-9">
        {s.points}
      </td>
      <td className={sc}>{s.played}</td>
      <td className={sc}>{s.wins}</td>
      <td className={sc}>{s.draws}</td>
      <td className={sc}>{s.losses}</td>
      <td className={`${sc} hidden md:table-cell`}>{s.goals_for}</td>
      <td className={`${sc} hidden md:table-cell`}>{s.goals_against}</td>
      <td className={`px-2 py-2.5 text-center tabular-nums text-sm hidden md:table-cell ${
        s.goal_diff > 0 ? "text-signal" : s.goal_diff < 0 ? "text-alert" : "text-frost/50"
      }`}>
        {s.goal_diff > 0 ? `+${s.goal_diff}` : s.goal_diff}
      </td>
      <td className="px-3 py-2.5 hidden sm:table-cell">
        <div className="flex gap-1">
          {(s.form ?? []).slice(-5).map((r, i) => <FormDot key={i} result={r} />)}
        </div>
      </td>
    </tr>
  );
}

// ─── Public component ─────────────────────────────────────────────────────────

export function StandingsTable({ standings }: { standings: Standing[] }) {
  const groups = groupByZone(standings);

  let offset = 0;
  const groupedWithOffsets = groups.map(group => {
    const start = offset;
    offset += group.rows.length;
    return { group, start };
  });

  const zones = Array.from(
    new Map(
      standings
        .filter(s => s.zone_color && s.zone_name)
        .map(s => [s.zone_color!, s.zone_name!])
    ).entries()
  ).map(([color, name]) => ({ color, name }));

  if (standings.length === 0) {
    return (
      <div className="py-12 flex flex-col items-center gap-2 text-center">
        <p className="text-frost/40 text-sm">Classificação não calculada para esta temporada.</p>
        <p className="text-frost/25 text-xs max-w-xs leading-relaxed">
          Execute <code className="text-frost/40">--mode=standings</code> para gerar.
        </p>
      </div>
    );
  }

  return (
    <div>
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

      {zones.length > 0 && (
        <div className="flex flex-wrap gap-x-5 gap-y-2 mt-3 px-1">
          {zones.map(z => (
            <div key={z.color} className="flex items-center gap-1.5">
              <span className="w-0.5 h-3.5 rounded-full" style={{ backgroundColor: z.color }} />
              <span className="text-frost/40 text-xs">{z.name}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
