"use client";

import Link from "next/link";
import type { Match } from "@scout/shared/types";
import { LiveDot } from "./live-dot";
import { useLiveMatch } from "@/lib/ws";

// ─── Color helpers ────────────────────────────────────────────────────────────

function getLuminance(hex: string): number {
  const c = hex.replace("#", "");
  const r = parseInt(c.slice(0, 2), 16) / 255;
  const g = parseInt(c.slice(2, 4), 16) / 255;
  const b = parseInt(c.slice(4, 6), 16) / 255;
  const lin = (x: number) => (x <= 0.03928 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4));
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

function visibleColor(primary: string, secondary: string): string {
  return getLuminance(primary) < 0.08 ? secondary : primary;
}

// ─── Score display ────────────────────────────────────────────────────────────

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

function formatClock(clock: Clock): string {
  if (!clock?.elapsed) return "";
  return clock.added_time ? `${clock.elapsed}'+${clock.added_time}` : `${clock.elapsed}'`;
}

function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
}

function TeamBlock({
  name, abbr, primary, secondary, side,
}: {
  name: string; abbr: string; primary: string; secondary: string; side: "home" | "away";
}) {
  const color = visibleColor(primary, secondary);
  return (
    <div className={`flex flex-col items-center gap-2 flex-1 ${side === "away" ? "" : ""}`}>
      <div
        className="w-12 h-12 rounded-xl flex items-center justify-center text-xs font-black text-white/90 shrink-0 shadow-lg"
        style={{
          backgroundColor: primary,
          boxShadow: `0 4px 20px ${color}50`,
        }}
      >
        {abbr.slice(0, 3)}
      </div>
      <span className="text-frost text-sm font-semibold text-center leading-tight max-w-[120px]">
        {name}
      </span>
    </div>
  );
}

// ─── Component ────────────────────────────────────────────────────────────────

export type FeaturedMatchBannerProps = {
  match: Match;
  variant: "live" | "upcoming";
  competitionName: string;
  competitionSlug: string;
  season: number;
};

export function FeaturedMatchBanner({
  match: initial, variant, competitionName, competitionSlug, season,
}: FeaturedMatchBannerProps) {
  const live = useLiveMatch<Match>(initial.id);
  const match = live ?? initial;

  const score  = match.score  as Score;
  const clock  = match.clock  as Clock;
  const isLive = match.status === "live" || match.status === "halftime";

  const homePrimary   = match.home_team?.colors?.primary   ?? "#1C2730";
  const homeSecondary = match.home_team?.colors?.secondary  ?? "#6B7280";
  const awayPrimary   = match.away_team?.colors?.primary   ?? "#1C2730";
  const awaySecondary = match.away_team?.colors?.secondary  ?? "#6B7280";

  const homeAccent = visibleColor(homePrimary, homeSecondary);
  const awayAccent = visibleColor(awayPrimary, awaySecondary);

  const compHref = `/competitions/${competitionSlug}/${season}`;

  return (
    <div
      className="relative rounded-2xl overflow-hidden mb-8"
      style={{
        background: `
          radial-gradient(ellipse 50% 160px at 15% 50%, ${homeAccent}28, transparent 65%),
          radial-gradient(ellipse 50% 160px at 85% 50%, ${awayAccent}28, transparent 65%),
          #141B22
        `,
      }}
    >
      {/* Top bar */}
      <div className="flex items-center justify-between px-5 pt-4 pb-2">
        <Link href={compHref} className="text-frost/40 text-xs hover:text-frost/70 transition-colors font-medium tracking-wide uppercase">
          {competitionName}
        </Link>
        {isLive ? (
          <div className="flex items-center gap-2 text-signal text-xs font-semibold">
            <LiveDot />
            <span>{formatClock(clock) || "Ao vivo"}</span>
          </div>
        ) : match.status === "halftime" ? (
          <span className="text-gold text-xs font-semibold">Intervalo</span>
        ) : (
          <span className="text-frost/40 text-xs">
            {variant === "upcoming" ? `hoje às ${formatTime(match.scheduled_at)}` : "Encerrado"}
          </span>
        )}
      </div>

      {/* Match body */}
      <div className="flex items-center justify-between px-5 py-4 gap-4">
        <TeamBlock
          name={match.home_team?.name ?? "—"}
          abbr={match.home_team?.abbr ?? "?"}
          primary={homePrimary}
          secondary={homeSecondary}
          side="home"
        />

        {/* Score / VS */}
        <div className="flex flex-col items-center gap-1.5 shrink-0 min-w-[80px]">
          {isLive || match.status === "finished" || match.status === "halftime" ? (
            <span className="text-frost text-4xl font-black tabular-nums tracking-tight">
              {score.home ?? 0}
              <span className="text-frost/20 mx-2">–</span>
              {score.away ?? 0}
            </span>
          ) : (
            <span className="text-frost/30 text-2xl font-bold tracking-widest">VS</span>
          )}
          {variant === "upcoming" && !isLive && (
            <span className="text-frost/35 text-[11px] font-medium">
              {formatTime(match.scheduled_at)}
            </span>
          )}
        </div>

        <TeamBlock
          name={match.away_team?.name ?? "—"}
          abbr={match.away_team?.abbr ?? "?"}
          primary={awayPrimary}
          secondary={awaySecondary}
          side="away"
        />
      </div>

      {/* Bottom rule */}
      <div
        className="h-px mx-5 mb-4"
        style={{
          background: `linear-gradient(to right, ${homeAccent}30, transparent 40%, transparent 60%, ${awayAccent}30)`,
        }}
      />
    </div>
  );
}
