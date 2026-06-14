"use client";

import { useState } from "react";
import type { KnockoutRound, KnockoutSeries, Match, Team } from "@scout/shared/types";

// ─── Layout constants (bracket tree) ─────────────────────────────────────────

const SLOT_H  = 96;   // px per bracket slot (card height + gap)
const CARD_H  = 80;   // px — collapsed series card height
const COL_W   = 256;  // px — round column width
const COL_GAP = 56;   // px — gap between columns (connector area)
const HDR_H   = 44;   // px — round header height

// ─── Translation table ────────────────────────────────────────────────────────

const ROUND_PT: Record<string, string> = {
  "Final":                              "Final",
  "3rd Place Final":                    "3º Lugar",
  "Semi-finals":                        "Semifinal",
  "Semi-Finals":                        "Semifinal",
  "Quarter-finals":                     "Quartas de Final",
  "Quarter-Finals":                     "Quartas de Final",
  "Round of 16":                        "Oitavas de Final",
  "Round of 32":                        "Round de 32",
  "Round of 64":                        "Primeira Fase",
  "1st Round":                          "Primeira Fase",
  "2nd Round":                          "Segunda Fase",
  "3rd Round":                          "Terceira Fase",
  "4th Round":                          "Quarta Fase",
  "5th Round":                          "Quinta Fase",
  "6th Round":                          "Sexta Fase",
  "Knockout Round Play-offs":           "Play-offs",
  "Play-offs":                          "Play-offs",
  "Promotion Play-offs - Semi-finals":  "Semifinal (Acesso)",
  "Promotion Play-offs - Final":        "Final (Acesso)",
  "Relegation Play-offs - Semi-finals": "Semifinal (Rebaixamento)",
  "Relegation Play-offs - Final":       "Final (Rebaixamento)",
};

function roundLabel(raw: string): string {
  return ROUND_PT[raw] ?? raw;
}

// ─── Score helpers ────────────────────────────────────────────────────────────

type Score = { home?: number; away?: number };

function aggregate(series: KnockoutSeries): { home: number; away: number } | null {
  if (series.legs.every(l => l.status !== "finished")) return null;
  let home = 0, away = 0;
  for (const leg of series.legs) {
    const s = leg.score as Score;
    if (leg.home_team_id === series.home_team_id) {
      home += s.home ?? 0;
      away += s.away ?? 0;
    } else {
      home += s.away ?? 0;
      away += s.home ?? 0;
    }
  }
  return { home, away };
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("pt-BR", { day: "numeric", month: "short" });
}

// ─── Whether rounds form a proper single-elimination bracket ─────────────────
// Requirements: each round has STRICTLY fewer series than the previous
// (no 1:1 hops between separate sub-brackets), ratio divides evenly,
// and the whole thing ends at exactly 1 series (the Final).

function isCleanBracket(rounds: KnockoutRound[]): boolean {
  if (rounds.length < 2) return false;
  for (let i = 0; i < rounds.length - 1; i++) {
    const n = rounds[i].series.length;
    const m = rounds[i + 1].series.length;
    // m must be strictly less (no equal-size consecutive rounds) and divide evenly
    if (m >= n || n % m !== 0) return false;
  }
  return rounds[rounds.length - 1].series.length === 1;
}

// ─── Team row ─────────────────────────────────────────────────────────────────

function TeamRow({
  team,
  score,
  winner,
}: {
  team?: Team;
  score: number | null;
  winner: boolean | null;
}) {
  const color =
    (team?.colors as { primary?: string } | undefined)?.primary ?? "#374151";
  const dimmed = winner === false;
  return (
    <div
      className={`flex items-center gap-3 transition-opacity ${
        dimmed ? "opacity-55" : ""
      }`}
    >
      <span
        className="w-3 h-3 rounded-full shrink-0 ring-1 ring-white/10"
        style={{ backgroundColor: color }}
      />
      <span className="flex-1 min-w-0 text-frost text-sm font-medium leading-tight">
        {team?.name ?? "A definir"}
      </span>
      {score != null && (
        <span
          className={`tabular-nums text-sm font-bold shrink-0 ${
            winner ? "text-frost" : "text-frost/50"
          }`}
        >
          {score}
        </span>
      )}
    </div>
  );
}

// ─── Bracket series card (compact, no expansion) ──────────────────────────────
// Used in the desktop bracket tree. Shows aggregate + winner highlight.

function BracketCard({ series }: { series: KnockoutSeries }) {
  const agg = aggregate(series);
  const decided = series.legs.length > 0 && series.legs.every(l => l.status === "finished");
  const homeWins = decided && agg != null && agg.home > agg.away;
  const awayWins = decided && agg != null && agg.away > agg.home;

  return (
    <div
      className="bg-ink border border-white/8 rounded-xl overflow-hidden select-none"
      style={{ height: CARD_H }}
    >
      <div className="px-4 h-full flex flex-col justify-center gap-2.5">
        <TeamRow
          team={series.home_team}
          score={decided ? (agg?.home ?? null) : null}
          winner={decided ? homeWins : null}
        />
        <div className="h-px bg-white/6" />
        <TeamRow
          team={series.away_team}
          score={decided ? (agg?.away ?? null) : null}
          winner={decided ? awayWins : null}
        />
      </div>
    </div>
  );
}

// ─── SVG connector lines between bracket columns ──────────────────────────────

function BracketConnectors({
  rounds,
  totalRows,
}: {
  rounds: KnockoutRound[];
  totalRows: number;
}) {
  const totalH = totalRows * SLOT_H;
  const totalW = rounds.length * COL_W + (rounds.length - 1) * COL_GAP;

  const lines: React.ReactNode[] = [];

  for (let ri = 0; ri < rounds.length - 1; ri++) {
    const fromRound = rounds[ri];
    const toRound = rounds[ri + 1];

    const fromX = ri * (COL_W + COL_GAP) + COL_W;
    const toX = (ri + 1) * (COL_W + COL_GAP);
    const midX = fromX + COL_GAP / 2;

    const ratio = fromRound.series.length / toRound.series.length;
    const fromSlotH = totalH / fromRound.series.length;
    const toSlotH = totalH / toRound.series.length;

    for (let ti = 0; ti < toRound.series.length; ti++) {
      const feederCount = ratio;
      const feederYs = Array.from({ length: feederCount }, (_, k) => {
        const fi = ti * feederCount + k;
        return fromSlotH * (fi + 0.5);
      });

      const targetY = toSlotH * (ti + 0.5);
      const groupTopY = Math.min(...feederYs);
      const groupBottomY = Math.max(...feederYs);
      const groupMidY = (groupTopY + groupBottomY) / 2;

      // Horizontal stubs from each feeder card to midX
      for (const fy of feederYs) {
        lines.push(
          <line
            key={`${ri}-${ti}-h1-${fy}`}
            x1={fromX}
            y1={fy}
            x2={midX}
            y2={fy}
            stroke="rgba(255,255,255,0.10)"
            strokeWidth={1.5}
          />
        );
      }

      // Vertical connector joining feeders at midX
      if (feederCount > 1) {
        lines.push(
          <line
            key={`${ri}-${ti}-v`}
            x1={midX}
            y1={groupTopY}
            x2={midX}
            y2={groupBottomY}
            stroke="rgba(255,255,255,0.10)"
            strokeWidth={1.5}
          />
        );
      }

      // Horizontal line from midX to target card
      lines.push(
        <line
          key={`${ri}-${ti}-h2`}
          x1={midX}
          y1={groupMidY}
          x2={toX}
          y2={targetY}
          stroke="rgba(255,255,255,0.10)"
          strokeWidth={1.5}
        />
      );
    }
  }

  return (
    <svg
      className="absolute top-0 left-0 pointer-events-none"
      width={totalW}
      height={totalH}
      viewBox={`0 0 ${totalW} ${totalH}`}
    >
      {lines}
    </svg>
  );
}

// ─── Bracket tree (desktop) ───────────────────────────────────────────────────

function BracketTree({ rounds }: { rounds: KnockoutRound[] }) {
  const totalRows = Math.max(...rounds.map(r => r.series.length));
  const totalH = totalRows * SLOT_H;
  const totalW = rounds.length * COL_W + (rounds.length - 1) * COL_GAP;

  return (
    <div className="overflow-x-auto pb-6 -mx-1 px-1">
      <div style={{ width: totalW, minWidth: totalW }}>
        {/* Round headers */}
        <div className="flex" style={{ height: HDR_H }}>
          {rounds.map((r, ri) => (
            <div
              key={r.label}
              className="shrink-0 flex items-end pb-2 justify-center"
              style={{
                width: COL_W,
                marginLeft: ri === 0 ? 0 : COL_GAP,
              }}
            >
              <span className="text-frost/35 text-xs font-semibold uppercase tracking-widest">
                {roundLabel(r.label)}
              </span>
            </div>
          ))}
        </div>

        {/* Cards + SVG connectors */}
        <div className="relative" style={{ height: totalH, width: totalW }}>
          <BracketConnectors rounds={rounds} totalRows={totalRows} />

          {rounds.map((round, ri) => {
            const colX = ri * (COL_W + COL_GAP);
            const roundSlotH = totalH / round.series.length;

            return round.series.map((series, si) => {
              const centerY = roundSlotH * (si + 0.5);
              const cardTop = Math.round(centerY - CARD_H / 2);

              return (
                <div
                  key={`${ri}-${si}`}
                  className="absolute"
                  style={{ left: colX, top: cardTop, width: COL_W }}
                >
                  <BracketCard series={series} />
                </div>
              );
            });
          })}
        </div>
      </div>
    </div>
  );
}

// ─── Accordion series card (tab view) ────────────────────────────────────────

function AccordionCard({
  series,
  isOpen,
  onToggle,
}: {
  series: KnockoutSeries;
  isOpen: boolean;
  onToggle: () => void;
}) {
  const agg = aggregate(series);
  const decided = series.legs.length > 0 && series.legs.every(l => l.status === "finished");
  const homeWins = decided && agg != null && agg.home > agg.away;
  const awayWins = decided && agg != null && agg.away > agg.home;
  const twoLegs = series.legs.length > 1;

  return (
    <div className="bg-ink border border-white/8 rounded-xl overflow-hidden">
      <button
        className={`w-full text-left px-5 py-5 ${
          twoLegs ? "cursor-pointer hover:bg-white/3 transition-colors" : "cursor-default"
        }`}
        onClick={() => twoLegs && onToggle()}
      >
        <div className="space-y-4">
          <TeamRow
            team={series.home_team}
            score={agg?.home ?? null}
            winner={decided ? homeWins : null}
          />
          <div className="h-px bg-white/6" />
          <TeamRow
            team={series.away_team}
            score={agg?.away ?? null}
            winner={decided ? awayWins : null}
          />
        </div>

        {twoLegs && (
          <div className="flex items-center justify-between mt-4 pt-3 border-t border-white/6">
            <span className="text-frost/30 text-xs">
              {decided
                ? `Agregado ${agg!.home}–${agg!.away}`
                : series.legs.some(l => l.status === "finished")
                ? "Em andamento"
                : "2 jogos"}
            </span>
            <span className="text-frost/25 text-xs">{isOpen ? "▲" : "▼"}</span>
          </div>
        )}

        {!twoLegs && series.legs[0]?.status === "scheduled" && (
          <p className="mt-3 text-frost/25 text-xs text-right">
            {formatDate(series.legs[0].scheduled_at)}
          </p>
        )}
      </button>

      {twoLegs && isOpen && (
        <div className="border-t border-white/8 divide-y divide-white/5">
          {series.legs.map((leg, i) => {
            const s = leg.score as Score;
            const isHome = leg.home_team_id === series.home_team_id;
            const legScore =
              leg.status === "finished"
                ? isHome
                  ? `${s.home ?? 0} – ${s.away ?? 0}`
                  : `${s.away ?? 0} – ${s.home ?? 0}`
                : null;
            return (
              <div
                key={leg.id}
                className="flex items-center justify-between px-5 py-3.5"
              >
                <span className="text-frost/40 text-xs">{formatDate(leg.scheduled_at)}</span>
                <span className="text-frost/30 text-xs">Jogo {i + 1}</span>
                {legScore ? (
                  <span className="text-frost text-sm font-mono tabular-nums font-semibold">
                    {legScore}
                  </span>
                ) : (
                  <span className="text-frost/25 text-xs italic">Agendado</span>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

// ─── Round tab navigation ─────────────────────────────────────────────────────

function RoundTabView({ rounds }: { rounds: KnockoutRound[] }) {
  const [activeIdx, setActiveIdx] = useState(() => {
    const lastFinished = [...rounds]
      .reverse()
      .findIndex(r => r.series.some(s => s.legs.some(l => l.status === "finished")));
    return lastFinished >= 0 ? rounds.length - 1 - lastFinished : 0;
  });
  const [openId, setOpenId] = useState<string | null>(null);

  const active = rounds[activeIdx];

  return (
    <div className="space-y-6">
      <div className="flex gap-2 overflow-x-auto pb-1 scrollbar-none">
        {rounds.map((r, i) => (
          <button
            key={r.label}
            onClick={() => {
              setActiveIdx(i);
              setOpenId(null);
            }}
            className={`px-4 py-2 rounded-lg text-sm font-medium whitespace-nowrap transition-colors ${
              i === activeIdx
                ? "bg-signal text-carbon font-semibold"
                : "text-frost/50 hover:text-frost hover:bg-white/5"
            }`}
          >
            {roundLabel(r.label)}
          </button>
        ))}
      </div>

      <div className="space-y-5">
        {active.series.map(s => {
          const id = `${s.home_team_id}-${s.away_team_id}`;
          return (
            <AccordionCard
              key={id}
              series={s}
              isOpen={openId === id}
              onToggle={() => setOpenId(prev => (prev === id ? null : id))}
            />
          );
        })}
      </div>
    </div>
  );
}

// ─── Empty state ──────────────────────────────────────────────────────────────

function EmptyBracket() {
  return (
    <div className="py-20 flex flex-col items-center gap-3 text-center">
      <div className="w-12 h-12 rounded-full bg-white/5 flex items-center justify-center mb-2">
        <svg
          className="w-6 h-6 text-frost/20"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          strokeWidth={1.5}
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3.75 3.75v4.5m0-4.5h4.5m-4.5 0L9 9M3.75 20.25v-4.5m0 4.5h4.5m-4.5 0L9 15M20.25 3.75h-4.5m4.5 0v4.5m0-4.5L15 9m5.25 11.25h-4.5m4.5 0v-4.5m0 4.5L15 15"
          />
        </svg>
      </div>
      <p className="text-frost/40 text-sm">Chaveamento ainda não disponível.</p>
      <p className="text-frost/25 text-xs max-w-xs leading-relaxed">
        Os dados de mata-mata serão exibidos assim que as fases eliminatórias forem importadas.
      </p>
    </div>
  );
}

// ─── Public component ─────────────────────────────────────────────────────────

export function KnockoutView({ rounds }: { rounds: KnockoutRound[] }) {
  if (rounds.length === 0) return <EmptyBracket />;

  const clean = isCleanBracket(rounds);

  return (
    <>
      {/* Desktop: bracket tree when rounds form a clean elimination bracket */}
      <div className="hidden lg:block">
        {clean ? <BracketTree rounds={rounds} /> : <RoundTabView rounds={rounds} />}
      </div>
      {/* Mobile: always use round tabs */}
      <div className="lg:hidden">
        <RoundTabView rounds={rounds} />
      </div>
    </>
  );
}
