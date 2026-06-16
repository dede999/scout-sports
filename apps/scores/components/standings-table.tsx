"use client";

import type { CSSProperties } from "react";
import Link from "next/link";
import type { Standing } from "@scout/shared/types";
import { TeamCrest } from "./team-crest";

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

// ─── Zone styling ─────────────────────────────────────────────────────────────

function zoneRowStyle(color: string | null): CSSProperties {
  if (!color) return { borderLeft: "3px solid transparent" };
  return { borderLeft: `3px solid ${color}`, backgroundColor: `${color}1A` };
}

function sortThirdPlaceTeams(standings: Standing[]): Standing[] {
  const thirds = standings.filter(s =>
    (s.rank_in_group === 3 || s.wc_rank != null) && s.played > 0,
  );
  const seen = new Set<string>();
  const unique = thirds.filter(s => {
    if (seen.has(s.team_id)) return false;
    seen.add(s.team_id);
    return true;
  });
  return unique.sort((a, b) => {
    const rankA = a.wc_rank ?? 99;
    const rankB = b.wc_rank ?? 99;
    if (rankA !== rankB) return rankA - rankB;
    if (b.points !== a.points) return b.points - a.points;
    if (b.goal_diff !== a.goal_diff) return b.goal_diff - a.goal_diff;
    return b.goals_for - a.goals_for;
  });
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

// Flat league standings row — no left border, soft background, zone label on right.
function LeagueRow({
  s, rank, color, isFirst, zoneName,
}: {
  s: Standing;
  rank: number;
  color: string | null;
  isFirst: boolean;
  zoneName: string | null;
}) {
  const sc = "px-2 py-2.5 text-center tabular-nums text-sm text-frost/70";

  const adj = (s.extra_stats?.points_adjustment as number | undefined) ?? 0;
  const adjReasons = (s.extra_stats?.adjustment_reasons as string[] | undefined) ?? [];

  return (
    <tr
      className="border-b border-white/5 last:border-0"
      style={color ? { backgroundColor: `${color}1A` } : undefined}
    >
      <td className="pl-4 pr-2 py-2.5 text-center text-sm text-frost/50 w-8 tabular-nums">
        {rank}
      </td>
      <td className="px-2 py-2.5">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2.5 group">
          <TeamCrest team={s.team} size="sm" />
          <span className="text-frost text-sm font-medium leading-none group-hover:text-signal transition-colors truncate" title={s.team?.name}>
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
      {/* Zone label — right column, visible only on first row of each zone */}
      <td className="pr-4 pl-2 py-2.5 text-right hidden lg:table-cell w-48">
        {isFirst && zoneName ? (
          <span className="text-frost/30 text-[11px] italic leading-none">{zoneName}</span>
        ) : null}
      </td>
    </tr>
  );
}

// Group-stage card row (Copa do Mundo, Libertadores groups) — keeps left border.
function GroupRow({
  s, rank, color,
}: {
  s: Standing; rank: number; color: string | null;
}) {
  return (
    <tr className="border-b border-white/5 last:border-0" style={zoneRowStyle(color)}>
      <td className="pl-3 pr-1 py-2.5 text-center text-xs text-frost/40 tabular-nums">{rank}</td>
      <td className="px-2 py-2.5">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2 group min-w-0">
          <TeamCrest team={s.team} size="sm" />
          <span className="text-frost text-sm font-medium truncate group-hover:text-signal transition-colors leading-none" title={s.team?.name}>
            {s.team?.name}
          </span>
        </Link>
      </td>
      <td className="px-1 py-2.5 text-center text-sm font-bold text-frost tabular-nums">{s.points}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.played}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.wins}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.draws}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.losses}</td>
      <td className={`px-1 py-2.5 text-center text-xs tabular-nums ${
        s.goal_diff > 0 ? "text-signal" : s.goal_diff < 0 ? "text-alert" : "text-frost/40"
      }`}>
        {s.goal_diff > 0 ? `+${s.goal_diff}` : s.goal_diff}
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
              <th className="pr-4 pl-2 py-2.5 hidden lg:table-cell w-48" />
            </tr>
          </thead>
          <tbody>
            {Array.from({ length: rows }).map((_, i) => (
              <tr key={i} className="border-b border-white/5">
                <td className="pl-4 pr-2 py-2.5 w-8">
                  <div className="h-3.5 w-4 mx-auto rounded bg-white/8 animate-pulse" />
                </td>
                <td className="px-2 py-2.5">
                  <div className="flex items-center gap-2.5">
                    <div className="w-3 h-3 rounded-full shrink-0 bg-white/8 animate-pulse" />
                    <div className="h-3.5 rounded bg-white/8 animate-pulse" style={{ width: `${60 + (i * 17) % 60}px` }} />
                  </div>
                </td>
                {[...Array(9)].map((_, j) => (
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
                <td className="pr-4 pl-2 py-2.5 hidden lg:table-cell w-48" />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ─── Group-stage card (Copa do Mundo, Libertadores groups) ────────────────────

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

const WC_RANK_QUALIFY = "#00C896";
const WC_RANK_ELIM    = "#FF4D4D";

function GroupCard({ groupName, rows }: { groupName: string | null; rows: Standing[] }) {
  const sorted = [...rows].sort((a, b) => (a.rank_in_group ?? 99) - (b.rank_in_group ?? 99));
  const zoned = groupByZone(sorted);
  return (
    <div className="bg-ink rounded-xl overflow-hidden">
      {groupName && (
        <div className="px-5 py-4 border-b border-white/8 bg-white/3">
          <span className="text-frost/55 text-xs font-semibold uppercase tracking-widest">
            {groupName}
          </span>
        </div>
      )}
      <table className="w-full border-collapse table-fixed">
        <colgroup>
          <col className="w-8" />
          <col />
          <col className="w-9" />
          <col className="w-8" />
          <col className="w-8" />
          <col className="w-8" />
          <col className="w-8" />
          <col className="w-10" />
        </colgroup>
        <thead>
          <tr className="border-b border-white/8">
            <th className="pl-3 pr-1 py-3 text-center text-[11px] text-frost/25 font-medium">#</th>
            <th className="px-2 py-3 text-left   text-[11px] text-frost/25 font-medium">Time</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/65 font-semibold">P</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/25 font-medium">J</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/25 font-medium">V</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/25 font-medium">E</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/25 font-medium">D</th>
            <th className="px-1 py-3 text-center text-[11px] text-frost/25 font-medium">SG</th>
          </tr>
        </thead>
        <tbody>
          {zoned.flatMap(group =>
            group.rows.map((s, ri) => (
              <GroupRow
                key={s.id}
                rank={s.rank_in_group ?? ri + 1}
                s={s}
                color={group.color}
              />
            ))
          )}
        </tbody>
      </table>
    </div>
  );
}

function ThirdPlaceRow({
  s, displayRank, color,
}: {
  s: Standing; displayRank: number; color: string;
}) {
  return (
    <tr className="border-b border-white/5 last:border-0" style={zoneRowStyle(color)}>
      <td className="pl-3 pr-1 py-2.5 text-center text-sm text-frost/50 tabular-nums">{displayRank}</td>
      <td className="px-2 py-2.5">
        <Link href={`/teams/${s.team_id}`} className="flex items-center gap-2 group min-w-0">
          <TeamCrest team={s.team} size="sm" />
          <span className="text-frost text-sm font-medium truncate group-hover:text-signal transition-colors" title={s.team?.name}>
            {s.team?.name}
          </span>
        </Link>
      </td>
      <td className="px-2 py-2.5 text-center text-xs text-frost/45 tabular-nums truncate">
        {s.group_name?.replace("Group ", "Gr ") ?? "—"}
      </td>
      <td className="px-1 py-2.5 text-center text-sm font-bold text-frost tabular-nums">{s.points}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.played}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.wins}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.draws}</td>
      <td className="px-1 py-2.5 text-center text-xs text-frost/60 tabular-nums">{s.losses}</td>
      <td className={`px-1 py-2.5 text-center text-xs tabular-nums ${
        s.goal_diff > 0 ? "text-signal" : s.goal_diff < 0 ? "text-alert" : "text-frost/40"
      }`}>
        {s.goal_diff > 0 ? `+${s.goal_diff}` : s.goal_diff}
      </td>
    </tr>
  );
}

function ThirdPlaceTable({ standings }: { standings: Standing[] }) {
  const sorted = sortThirdPlaceTeams(standings);
  if (sorted.length === 0) return null;

  return (
    <div className="mt-14">
      <div className="flex flex-wrap items-center gap-2 mb-4 px-1">
        <span className="text-frost/50 text-xs font-semibold uppercase tracking-widest">
          Ranking de 3os Lugares
        </span>
        <span className="text-[10px] px-2 py-0.5 rounded-full bg-signal/15 text-signal border border-signal/25">
          Classificados (top 8)
        </span>
        <span className="text-[10px] px-2 py-0.5 rounded-full bg-alert/15 text-alert border border-alert/25">
          Eliminados
        </span>
      </div>
      <div className="bg-ink rounded-xl overflow-hidden">
        <table className="w-full border-collapse table-fixed">
          <colgroup>
            <col className="w-8" />
            <col />
            <col className="w-14" />
            <col className="w-9" />
            <col className="w-8" />
            <col className="w-8" />
            <col className="w-8" />
            <col className="w-8" />
            <col className="w-10" />
          </colgroup>
          <thead>
            <tr className="border-b border-white/10">
              <th className="pl-3 pr-1 py-2.5 text-center text-xs text-frost/30 font-medium">#</th>
              <th className="px-2 py-2.5 text-left text-xs text-frost/30 font-medium">Time</th>
              <th className="px-2 py-2.5 text-center text-xs text-frost/30 font-medium">Gr</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost font-semibold">P</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost/30 font-medium">J</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost/30 font-medium">V</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost/30 font-medium">E</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost/30 font-medium">D</th>
              <th className="px-1 py-2.5 text-center text-xs text-frost/30 font-medium">SG</th>
            </tr>
          </thead>
          <tbody>
            {sorted.map((s, i) => (
              <ThirdPlaceRow
                key={s.id}
                s={s}
                displayRank={i + 1}
                color={i < 8 ? WC_RANK_QUALIFY : WC_RANK_ELIM}
              />
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ─── Flat league header ───────────────────────────────────────────────────────

const LeagueTableHeader = () => (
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
    <th className="pr-4 pl-2 py-2.5 hidden lg:table-cell w-48" />
  </tr>
);

// ─── Public component ─────────────────────────────────────────────────────────

export function StandingsTable({ standings, layout = "stacked" }: {
  standings: Standing[];
  layout?: "stacked" | "grid";
}) {
  const isGroupStage = standings.some(s => s.group_name);
  const standingGroups = groupByGroupName(standings);

  const thirdPlaceRanking = sortThirdPlaceTeams(standings);

  const zoneGroups = groupByZone(standings);
  let offset = 0;
  const zoneGroupsWithOffset = zoneGroups.map(group => {
    const start = offset;
    offset += group.rows.length;
    return { group, start };
  });

  const adjustments = standings
    .filter(s => (s.extra_stats?.points_adjustment as number | undefined) ?? 0)
    .map(s => ({
      name:    s.team?.name ?? s.team_id,
      adj:     s.extra_stats!.points_adjustment as number,
      raw:     s.extra_stats!.points_raw as number,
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

  return (
    <div>
      {isGroupStage && layout === "grid" ? (
        // Group-stage grid: one card per group (Copa do Mundo, Libertadores)
        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-5">
          {standingGroups.map(({ groupName, rows }) => (
            <GroupCard key={groupName ?? "default"} groupName={groupName} rows={rows} />
          ))}
        </div>
      ) : (
        // Flat table — Wikipedia-style with zone spacing
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead><LeagueTableHeader /></thead>
            <tbody>
              {isGroupStage
                // Flat group-stage (stacked layout): group header rows
                ? standingGroups.flatMap(({ groupName, rows }) => [
                    <tr key={`hdr-${groupName}`} className="border-b border-white/10 bg-white/3">
                      <td colSpan={12} className="pl-4 py-1.5">
                        <span className="text-frost/40 text-[11px] font-semibold uppercase tracking-widest">
                          {groupName}
                        </span>
                      </td>
                    </tr>,
                    ...groupByZone(
                      [...rows].sort((a, b) => (a.rank_in_group ?? 99) - (b.rank_in_group ?? 99))
                    ).flatMap(group =>
                      group.rows.map((s, ri) => (
                        <LeagueRow
                          key={s.id}
                          s={s}
                          rank={s.rank_in_group ?? ri + 1}
                          color={group.color}
                          isFirst={ri === 0}
                          zoneName={null}
                        />
                      ))
                    ),
                  ])
                // Regular league: zone groups with spacer rows between them
                : zoneGroupsWithOffset.flatMap(({ group, start }, gi) => [
                    // Spacer between zone groups — a thin gap row using the page background
                    ...(gi > 0 ? [
                      <tr key={`spacer-${gi}`}>
                        <td
                          colSpan={12}
                          className="p-0 h-[3px]"
                          style={{ backgroundColor: "var(--color-carbon, #0E1117)" }}
                        />
                      </tr>,
                    ] : []),
                    ...group.rows.map((s, ri) => (
                      <LeagueRow
                        key={s.id}
                        s={s}
                        rank={start + ri + 1}
                        color={group.color}
                        isFirst={ri === 0}
                        zoneName={group.name}
                      />
                    )),
                  ])
              }
            </tbody>
          </table>
        </div>
      )}

      {/* 3rd-place ranking (Copa do Mundo) */}
      {thirdPlaceRanking.length > 0 && (
        <ThirdPlaceTable standings={standings} />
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
