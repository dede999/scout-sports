"use client";

import { useState, useEffect, useRef } from "react";
import type { Match, MatchEvent, MatchEventType, MatchStatus } from "@scout/shared/types";
import { LiveDot } from "./live-dot";
import { TeamCrest } from "./team-crest";
import { useLiveMatch } from "@/lib/ws";

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

function formatClock(clock: Clock): string {
  if (!clock?.elapsed) return "";
  return clock.added_time ? `${clock.elapsed}'+${clock.added_time}` : `${clock.elapsed}'`;
}

function formatScheduled(iso: string): string {
  return new Date(iso).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
}

function teamLabel(team: Match["home_team"], compact: boolean): string {
  if (!team) return "—";
  if (compact && team.abbr?.trim()) return team.abbr.trim();
  return team.name;
}

const EVENT_ICON: Partial<Record<MatchEventType, string>> = {
  goal: "⚽", own_goal: "⚽", penalty_goal: "⚽",
  yellow: "🟨", red: "🟥", sub: "↕",
};

function StatusBadge({ status, clock, compact = false }: { status: MatchStatus; clock: Clock; compact?: boolean }) {
  const cls = compact ? "text-[10px]" : "text-xs";
  if (status === "live") {
    return (
      <div className={`flex items-center gap-1 text-signal font-mono ${cls}`}>
        <LiveDot />
        <span>{formatClock(clock)}</span>
      </div>
    );
  }
  if (status === "halftime") return <span className={`text-gold ${cls}`}>Intervalo</span>;
  if (status === "finished")  return <span className={`text-frost/30 ${cls}`}>Encerrado</span>;
  if (status === "postponed") return <span className={`text-orange ${cls}`}>Adiado</span>;
  if (status === "cancelled") return <span className={`text-alert ${cls}`}>Cancelado</span>;
  return null;
}

function EventRow({ event, isHome }: { event: MatchEvent; isHome: boolean }) {
  const icon = EVENT_ICON[event.type] ?? "•";
  const clock = formatClock(event.clock_snapshot as Clock);
  const player = (event.payload?.player_name ?? "") as string;

  return (
    <div className={`flex items-center gap-1 text-xs text-frost/70 ${isHome ? "" : "flex-row-reverse text-right"}`}>
      <span className="shrink-0">{icon}</span>
      {player && <span className="truncate max-w-[140px]">{player}</span>}
      {clock && <span className="text-frost/40 font-mono shrink-0">{clock}</span>}
    </div>
  );
}

function GoalLine({ events, homeTeamId }: { events: MatchEvent[]; homeTeamId: string }) {
  const goals = events.filter(e =>
    e.type === "goal" || e.type === "own_goal" || e.type === "penalty_goal"
  );
  if (!goals.length) return null;

  const home = goals.filter(e => e.team_id === homeTeamId);
  const away = goals.filter(e => e.team_id !== homeTeamId);

  const fmt = (evs: MatchEvent[]) =>
    evs.map(e => {
      const p = (e.payload?.player_name ?? "") as string;
      const clock = formatClock(e.clock_snapshot as Clock);
      return [p, clock].filter(Boolean).join(" ");
    }).join(", ");

  return (
    <div className="flex justify-between px-4 pb-2 text-[11px] text-frost/40 leading-snug">
      <span className="flex-1 truncate">{fmt(home)}</span>
      <span className="flex-1 text-right truncate">{fmt(away)}</span>
    </div>
  );
}

function EventsTimeline({ events, homeTeamId }: { events: MatchEvent[]; homeTeamId: string }) {
  const visible = events.filter(e => e.type !== "full_time" && e.type !== "half_time");
  if (!visible.length) return (
    <div className="border-t border-white/5 px-4 py-3">
      <p className="text-frost/30 text-xs text-center">Sem eventos disponíveis para esta partida.</p>
    </div>
  );

  return (
    <div className="border-t border-white/5 px-4 py-3 space-y-1.5">
      {visible.map(e => (
        <EventRow key={e.id} event={e} isHome={e.team_id === homeTeamId} />
      ))}
    </div>
  );
}

function CompactMatchHeader({
  match, score, clock, hasScore,
}: {
  match: Match; score: Score; clock: Clock; hasScore: boolean;
}) {
  return (
    <div className="px-3 py-2.5 space-y-1">
      <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2">
        <div className="flex items-center gap-1.5 justify-end min-w-0">
          <span className="text-frost text-xs font-medium text-right truncate leading-tight" title={match.home_team?.name}>
            {teamLabel(match.home_team, true)}
          </span>
          <TeamCrest team={match.home_team} size="sm" />
        </div>
        <div className="text-center shrink-0 min-w-[52px]">
          {hasScore ? (
            <span className="text-frost text-base font-bold tabular-nums leading-none">
              {score.home ?? 0}
              <span className="text-frost/20 mx-0.5">–</span>
              {score.away ?? 0}
            </span>
          ) : (
            <span className="text-frost/50 text-xs tabular-nums">{formatScheduled(match.scheduled_at)}</span>
          )}
        </div>
        <div className="flex items-center gap-1.5 min-w-0">
          <TeamCrest team={match.away_team} size="sm" />
          <span className="text-frost text-xs font-medium truncate leading-tight" title={match.away_team?.name}>
            {teamLabel(match.away_team, true)}
          </span>
        </div>
      </div>
      <div className="flex justify-center">
        <StatusBadge status={match.status} clock={clock} compact />
      </div>
    </div>
  );
}

function StandardMatchHeader({
  match, score, clock, hasScore,
}: {
  match: Match; score: Score; clock: Clock; hasScore: boolean;
}) {
  return (
    <div className="flex items-center gap-3 px-4 py-3">
      <div className="flex items-center gap-2 flex-1 justify-end min-w-0">
        <span className="text-frost text-sm font-medium text-right truncate leading-tight" title={match.home_team?.name}>
          {match.home_team?.name ?? "—"}
        </span>
        <TeamCrest team={match.home_team} />
      </div>
      <div className="flex flex-col items-center gap-0.5 min-w-[72px] shrink-0">
        {hasScore ? (
          <span className="text-frost text-xl font-bold tabular-nums leading-none">
            {score.home ?? 0}
            <span className="text-frost/20 mx-1">—</span>
            {score.away ?? 0}
          </span>
        ) : (
          <span className="text-frost/50 text-sm tabular-nums">{formatScheduled(match.scheduled_at)}</span>
        )}
        <StatusBadge status={match.status} clock={clock} />
      </div>
      <div className="flex items-center gap-2 flex-1 min-w-0">
        <TeamCrest team={match.away_team} />
        <span className="text-frost text-sm font-medium truncate leading-tight" title={match.away_team?.name}>
          {match.away_team?.name ?? "—"}
        </span>
      </div>
    </div>
  );
}

export function MatchCard({
  match: initial,
  plain = false,
  compact = false,
}: {
  match: Match;
  plain?: boolean;
  compact?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [detail, setDetail] = useState<Match | null>(null);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const fetchAttempted = useRef(false);
  const live = useLiveMatch<Match>(initial.id);
  const match = live ?? initial;

  useEffect(() => {
    if (!open || fetchAttempted.current) return;
    fetchAttempted.current = true;
    setLoadingDetail(true);
    fetch(`${API}/v1/matches/${match.id}`)
      .then(r => r.json())
      .then(({ data }) => setDetail(data as Match))
      .catch(() => {})
      .finally(() => setLoadingDetail(false));
  }, [open, match.id]);

  const displayMatch = detail ?? match;
  const score  = match.score  as Score;
  const clock  = match.clock  as Clock;
  const isLive = match.status === "live" || match.status === "halftime";
  const hasScore = isLive || match.status === "finished";

  const goals = (displayMatch.events ?? []).filter(e =>
    e.type === "goal" || e.type === "own_goal" || e.type === "penalty_goal"
  );
  const showGoals = hasScore && goals.length > 0;
  const showTimeline = open && !loadingDetail;

  const outerClass = plain
    ? "cursor-pointer hover:bg-white/5 transition-colors"
    : "bg-ink rounded-xl mb-2 cursor-pointer hover:bg-slate/60 transition-colors";

  const Header = compact ? CompactMatchHeader : StandardMatchHeader;

  return (
    <article className={outerClass} onClick={() => setOpen(o => !o)} role="button" aria-expanded={open}>
      <Header match={match} score={score} clock={clock} hasScore={hasScore} />
      {showGoals && <GoalLine events={displayMatch.events!} homeTeamId={match.home_team_id} />}
      {open && loadingDetail && (
        <div className="border-t border-white/5 px-4 py-3">
          <p className="text-frost/30 text-xs text-center animate-pulse">Carregando…</p>
        </div>
      )}
      {showTimeline && (
        <EventsTimeline events={displayMatch.events ?? []} homeTeamId={match.home_team_id} />
      )}
    </article>
  );
}
