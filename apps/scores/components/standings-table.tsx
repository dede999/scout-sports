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

  const adj = (s.extra_stats?.points_adjustment as number | undefined) ?? 0;
  const adjReasons = (s.extra_stats?.adjustment_reasons as string[] | undefined) ?? [];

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
        <span className="flex items-center justify-center gap-1">
          {s.points}
          {adj < 0 && (
            <span
              className="text-[10px] font-semibold text-alert leading-none"
              title={adjReasons.join(" · ")}
            >
              *
            </span>
          )}
        </span>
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

// ─── Skeleton ─────────────────────────────────────────────────────────────────

export function StandingsTableSkeleton({ rows = 20 }: { rows?: number }) {
  return (
    <div>
      <div className="bg-ink rounded-xl overflow-hidden">
        <table className="w-full border-collapse">
          <thead>
            <tr className="border-b border-white/10">
              <th className="pl-4 pr-2 py-2.5 w-8" />
              <th className="px-2 py-2.5 text-left text-xs text-frost/30 font-medium">Time</th>
              <th className="px-2 py-2.5 w-9" />
              {["J","V","E","D"].map(h => (
                <th key={h} className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">{h}</th>
              ))}
              <th className="px-2 py-2.5 hidden md:table-cell" />
              <th className="px-2 py-2.5 hidden md:table-cell" />
              <th className="px-2 py-2.5 hidden md:table-cell" />
              <th className="px-3 py-2.5 hidden sm:table-cell" />
            </tr>
          </thead>
          <tbody>
            {Array.from({ length: rows }).map((_, i) => (
              <tr key={i} className="border-b border-white/5" style={{ borderLeft: "3px solid transparent" }}>
                <td className="pl-4 pr-2 py-2.5 w-8">
                  <div className="h-3.5 w-4 mx-auto rounded bg-white/8 animate-pulse" />
                </td>
                <td className="px-2 py-2.5">
                  <div className="flex items-center gap-2.5">
                    <div className="w-3 h-3 rounded-full shrink-0 bg-white/8 animate-pulse" />
                    <div className="h-3.5 rounded bg-white/8 animate-pulse" style={{ width: `${60 + (i * 17) % 60}px` }} />
                  </div>
                </td>
                {[...Array(8)].map((_, j) => (
                  <td key={j} className={`px-2 py-2.5 text-center ${j >= 5 ? "hidden md:table-cell" : ""}`}>
                    <div className="h-3.5 w-6 mx-auto rounded bg-white/8 animate-pulse" />
                  </td>
                ))}
                <td className="px-3 py-2.5 hidden sm:table-cell">
                  <div className="flex gap-1">
                    {[...Array(5)].map((_, k) => (
                      <div key={k} className="w-5 h-5 rounded-full bg-white/8 animate-pulse" />
                    ))}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ─── Group-stage grouping ─────────────────────────────────────────────────────

type StandingGroup = { groupName: string | null; rows: Standing[] };

function groupByGroupName(standings: Standing[]): StandingGroup[] {
  const hasGroups = standings.some(s => s.group_name);
  if (!hasGroups) return [{ groupName: null, rows: standings }];

  const map = new Map<string, Standing[]>();
  for (const s of standings) {
    const key = s.group_name ?? "—";
    const arr = map.get(key) ?? [];
    arr.push(s);
    map.set(key, arr);
  }
  return [...map.entries()]
    .map(([groupName, rows]) => ({ groupName, rows }))
    .sort((a, b) => (a.groupName ?? "").localeCompare(b.groupName ?? ""));
}

// Colors used in the 3rd-place ranking section (not from DB zones)
const WC_RANK_QUALIFY  = "#00C896"; // top 8 advance
const WC_RANK_ELIM     = "#FF4D4D"; // bottom 4 out

function wcRankColor(wc_rank: number): string {
  return wc_rank <= 8 ? WC_RANK_QUALIFY : WC_RANK_ELIM;
}

// ─── Grid layout: one card per group ─────────────────────────────────────────

function GroupCard({ groupName, rows }: { groupName: string | null; rows: Standing[] }) {
  const zoned = groupByZone(rows);
  return (
    <div className="bg-ink rounded-xl overflow-hidden">
      {groupName && (
        <div className="px-5 py-4 border-b border-white/8 bg-white/3">
          <span className="text-frost/55 text-xs font-semibold uppercase tracking-widest">
            {groupName}
          </span>
        </div>
      )}
      <table className="w-full border-collapse">
        <thead>
          <tr className="border-b border-white/8">
            <th className="pl-4 pr-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-8">#</th>
            <th className="px-2 py-3.5 text-left text-[11px] text-frost/25 font-medium">Time</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/65 font-semibold w-8">P</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-7">J</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-7">V</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-7">E</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-7">D</th>
            <th className="px-2 py-3.5 text-center text-[11px] text-frost/25 font-medium w-9">SG</th>
          </tr>
        </thead>
        <tbody>
          {zoned.flatMap(group =>
            group.rows.map((s, ri) => {
              const primary = (s.team?.colors as { primary?: string } | undefined)?.primary ?? "#555";
              const color = group.color;
              const rowStyle: React.CSSProperties = color
                ? { borderLeft: `3px solid ${color}`, backgroundColor: `${color}0D` }
                : { borderLeft: "3px solid transparent" };
              return (
                <tr key={s.id} className="border-b border-white/5 last:border-0" style={rowStyle}>
                  <td className="pl-4 pr-2 py-4 text-center text-xs text-frost/40 tabular-nums">
                    {s.rank_in_group ?? ri + 1}
                  </td>
                  <td className="px-2 py-4">
                    <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2.5 group">
                      <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: primary }} />
                      <span className="text-frost text-sm font-medium truncate group-hover:text-signal transition-colors leading-none">
                        {s.team?.name}
                      </span>
                    </Link>
                  </td>
                  <td className="px-2 py-4 text-center text-sm font-bold text-frost tabular-nums">{s.points}</td>
                  <td className="px-2 py-4 text-center text-xs text-frost/60 tabular-nums">{s.played}</td>
                  <td className="px-2 py-4 text-center text-xs text-frost/60 tabular-nums">{s.wins}</td>
                  <td className="px-2 py-4 text-center text-xs text-frost/60 tabular-nums">{s.draws}</td>
                  <td className="px-2 py-4 text-center text-xs text-frost/60 tabular-nums">{s.losses}</td>
                  <td className={`px-2 py-4 text-center text-xs tabular-nums ${
                    s.goal_diff > 0 ? "text-signal" : s.goal_diff < 0 ? "text-alert" : "text-frost/40"
                  }`}>
                    {s.goal_diff > 0 ? `+${s.goal_diff}` : s.goal_diff}
                  </td>
                </tr>
              );
            })
          )}
        </tbody>
      </table>
    </div>
  );
}

// ─── Public component ─────────────────────────────────────────────────────────

export function StandingsTable({ standings, layout = "stacked" }: {
  standings: Standing[];
  layout?: "stacked" | "grid";
}) {
  const isGroupStage = standings.some(s => s.group_name);
  const standingGroups = groupByGroupName(standings);

  // 3rd-place ranking: teams with wc_rank set, sorted by their ranking position
  const thirdPlaceRanking = standings
    .filter(s => s.wc_rank != null)
    .sort((a, b) => (a.wc_rank ?? 99) - (b.wc_rank ?? 99));

  // For zone grouping within each standing group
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

  // Collect all adjustment notes to render in the legend.
  const adjustments = standings
    .filter(s => (s.extra_stats?.points_adjustment as number | undefined) ?? 0)
    .map(s => ({
      name: s.team?.name ?? s.team_id,
      adj:  s.extra_stats!.points_adjustment as number,
      raw:  s.extra_stats!.points_raw as number,
      reasons: s.extra_stats!.adjustment_reasons as string[],
    }));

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

  const tableHeader = (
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
  );

  return (
    <div>
      {isGroupStage && layout === "grid" ? (
        // 2 groups per row — wider cards, more readable team names
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-8">
          {standingGroups
            .map(({ groupName, rows }) => (
            <GroupCard key={groupName ?? "default"} groupName={groupName} rows={rows} />
          ))}
        </div>
      ) : (
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead>{tableHeader}</thead>
            <tbody>
              {isGroupStage
                ? standingGroups.flatMap(({ groupName, rows }) => [
                    <tr key={`header-${groupName}`} className="border-b border-white/10 bg-white/3">
                      <td colSpan={11} className="pl-4 py-1.5">
                        <span className="text-frost/40 text-[11px] font-semibold uppercase tracking-widest">
                          {groupName}
                        </span>
                      </td>
                    </tr>,
                    ...groupByZone(rows).flatMap(group =>
                      group.rows.map((s, ri) => (
                        <ZoneRow
                          key={s.id}
                          s={s}
                          rank={s.rank_in_group ?? ri + 1}
                          color={group.color}
                          isFirst={ri === 0}
                          isLast={ri === group.rows.length - 1}
                        />
                      ))
                    ),
                  ])
                : groupedWithOffsets.flatMap(({ group, start }) =>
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

      {/* 3rd-place ranking — shown when wc_rank data is available */}
      {thirdPlaceRanking.length > 0 && (
        <div className="mt-14">
          <div className="bg-ink rounded-xl overflow-hidden">
            <table className="w-full border-collapse">
              <thead>
                <tr className="border-b border-white/10 bg-white/3">
                  <td colSpan={11} className="pl-4 py-3">
                    <span className="text-frost/50 text-xs font-semibold uppercase tracking-widest">
                      Ranking de 3os Lugares
                    </span>
                  </td>
                </tr>
                {tableHeader}
              </thead>
              <tbody>
                {thirdPlaceRanking.map((s, i) => {
                  const rank = s.wc_rank ?? i + 1;
                  const color = wcRankColor(rank);
                  return (
                    <ZoneRow
                      key={s.id}
                      s={s}
                      rank={rank}
                      color={color}
                      isFirst={i === 0}
                      isLast={i === thirdPlaceRanking.length - 1}
                    />
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="flex flex-wrap gap-x-5 gap-y-2 mt-3 px-1">
            <div className="flex items-center gap-1.5">
              <span className="w-0.5 h-3.5 rounded-full" style={{ backgroundColor: WC_RANK_QUALIFY }} />
              <span className="text-frost/40 text-xs">Classificados (8 melhores 3os)</span>
            </div>
            <div className="flex items-center gap-1.5">
              <span className="w-0.5 h-3.5 rounded-full" style={{ backgroundColor: WC_RANK_ELIM }} />
              <span className="text-frost/40 text-xs">Eliminados</span>
            </div>
          </div>
        </div>
      )}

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

      {adjustments.length > 0 && (
        <div className="mt-2 px-1 space-y-0.5">
          {adjustments.map(a => (
            <p key={a.name} className="text-xs text-frost/35">
              <span className="text-alert font-semibold">*</span>{" "}
              <span className="text-frost/55">{a.name}</span>
              {" — "}pts originais: <span className="tabular-nums">{a.raw}</span>
              {" ("}
              <span className="text-alert tabular-nums">{a.adj}</span>
              {") · "}
              <span className="italic">{a.reasons.join(", ")}</span>
            </p>
          ))}
        </div>
      )}
    </div>
  );
}
