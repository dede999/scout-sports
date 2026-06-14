"use client";

import { useState, useEffect, useRef } from "react";
import type { Match, MatchEvent, MatchEventType, MatchStatus, Team } from "@scout/shared/types";
import { LiveDot } from "./live-dot";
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

const EVENT_ICON: Partial<Record<MatchEventType, string>> = {
  goal: "⚽", own_goal: "⚽", penalty_goal: "⚽",
  yellow: "🟨", red: "🟥", sub: "↕",
};

function TeamCrest({ team }: { team?: Team }) {
  if (!team) return <div className="w-7 h-7 rounded-full bg-slate shrink-0" />;

  const fallback = (
    <div
      className="w-7 h-7 rounded-full flex items-center justify-center text-[9px] font-bold text-white shrink-0"
      style={{ backgroundColor: team.colors?.primary ?? "#1C2730" }}
    >
      {team.abbr?.trim().slice(0, 3) ?? "?"}
    </div>
  );

  if (!team.crest_url) return fallback;

  return (
    <img
      src={team.crest_url}
      alt={team.name}
      className="w-7 h-7 object-contain shrink-0"
      onError={(e) => {
        const el = e.currentTarget;
        el.style.display = "none";
        const parent = el.parentElement;
        if (parent) {
          const div = document.createElement("div");
          div.className = "w-7 h-7 rounded-full flex items-center justify-center text-[9px] font-bold text-white shrink-0";
          div.style.backgroundColor = team.colors?.primary ?? "#1C2730";
          div.textContent = team.abbr?.trim().slice(0, 3) ?? "?";
          parent.insertBefore(div, el);
        }
      }}
    />
  );
}

function StatusBadge({ status, clock }: { status: MatchStatus; clock: Clock }) {
  if (status === "live") {
    return (
      <div className="flex items-center gap-1.5 text-signal text-xs font-mono">
        <LiveDot />
        <span>{formatClock(clock)}</span>
      </div>
    );
  }
  if (status === "halftime") return <span className="text-gold text-xs">Intervalo</span>;
  if (status === "finished")  return <span className="text-frost/30 text-xs">Encerrado</span>;
  if (status === "postponed") return <span className="text-orange text-xs">Adiado</span>;
  if (status === "cancelled") return <span className="text-alert text-xs">Cancelado</span>;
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

// ─── Main component ───────────────────────────────────────────────────────────

export function MatchCard({ match: initial, plain = false }: { match: Match; plain?: boolean }) {
  const [open, setOpen] = useState(false);
  const [detail, setDetail] = useState<Match | null>(null);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const fetchAttempted = useRef(false);
  const live = useLiveMatch<Match>(initial.id);
  const match = live ?? initial;

  // Lazy-fetch full match detail (events) on first expand.
  // useRef guards against re-fetching: once attempted (success or failure),
  // we never retry — avoids an infinite loop when the response has no events.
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

  return (
    <article
      className={outerClass}
      onClick={() => setOpen(o => !o)}
      role="button"
      aria-expanded={open}
    >
      {/* Header row */}
      <div className="flex items-center gap-3 px-4 py-3">
        {/* Home */}
        <div className="flex items-center gap-2 flex-1 justify-end min-w-0">
          <span className="text-frost text-sm font-medium text-right truncate leading-tight">
            {match.home_team?.name ?? "—"}
          </span>
          <TeamCrest team={match.home_team} />
        </div>

        {/* Score / time */}
        <div className="flex flex-col items-center gap-0.5 min-w-[72px]">
          {hasScore ? (
            <span className="text-frost text-xl font-bold tabular-nums leading-none">
              {score.home ?? 0}
              <span className="text-frost/20 mx-1">—</span>
              {score.away ?? 0}
            </span>
          ) : (
            <span className="text-frost/50 text-sm tabular-nums">
              {formatScheduled(match.scheduled_at)}
            </span>
          )}
          <StatusBadge status={match.status} clock={clock} />
        </div>

        {/* Away */}
        <div className="flex items-center gap-2 flex-1 min-w-0">
          <TeamCrest team={match.away_team} />
          <span className="text-frost text-sm font-medium truncate leading-tight">
            {match.away_team?.name ?? "—"}
          </span>
        </div>
      </div>

      {/* Goal scorers — shown inline when events are loaded */}
      {showGoals && (
        <GoalLine events={displayMatch.events!} homeTeamId={match.home_team_id} />
      )}

      {/* Loading indicator */}
      {open && loadingDetail && (
        <div className="border-t border-white/5 px-4 py-3">
          <p className="text-frost/30 text-xs text-center animate-pulse">Carregando…</p>
        </div>
      )}

      {/* Events (expanded) */}
      {showTimeline && (
        <EventsTimeline
          events={displayMatch.events ?? []}
          homeTeamId={match.home_team_id}
        />
      )}
    </article>
  );
}
