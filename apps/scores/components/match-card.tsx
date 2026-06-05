"use client";

import { useState } from "react";
import type { Match, MatchEvent, MatchEventType, MatchStatus, Team } from "@scout/shared/types";
import { LiveDot } from "./live-dot";
import { useLiveMatch } from "@/lib/ws";

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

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
  if (team.crest_url) {
    return (
      <img
        src={team.crest_url}
        alt={team.name}
        className="w-7 h-7 object-contain shrink-0"
      />
    );
  }
  return (
    <div
      className="w-7 h-7 rounded-full flex items-center justify-center text-[9px] font-bold text-white shrink-0"
      style={{ backgroundColor: team.colors?.primary ?? "#1C2730" }}
    >
      {team.abbr.slice(0, 3)}
    </div>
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
  if (status === "finished") return <span className="text-frost/40 text-xs">Encerrado</span>;
  if (status === "postponed") return <span className="text-orange text-xs">Adiado</span>;
  if (status === "cancelled") return <span className="text-alert text-xs">Cancelado</span>;
  return null;
}

function EventRow({ event, isHome }: { event: MatchEvent; isHome: boolean }) {
  const icon = EVENT_ICON[event.type] ?? "•";
  const clock = formatClock(event.clock_snapshot as Clock);
  const player = (event.payload?.player_name ?? "") as string;

  return (
    <div className={`flex items-center gap-1 text-xs text-frost/70 ${isHome ? "" : "flex-row-reverse"}`}>
      <span>{icon}</span>
      {player && <span className="truncate max-w-[120px]">{player}</span>}
      {clock && <span className="text-frost/40 font-mono shrink-0">{clock}</span>}
    </div>
  );
}

function EventsTimeline({ events, homeTeamId }: { events: MatchEvent[]; homeTeamId: string }) {
  const visible = events.filter(e => e.type !== "full_time" && e.type !== "half_time");
  if (!visible.length) return null;

  return (
    <div className="border-t border-white/5 px-4 py-3 space-y-1.5">
      {visible.map(e => (
        <EventRow key={e.id} event={e} isHome={e.team_id === homeTeamId} />
      ))}
    </div>
  );
}

export function MatchCard({ match: initial }: { match: Match }) {
  const [open, setOpen] = useState(false);
  const live = useLiveMatch<Match>(initial.id);
  const match = live ?? initial;

  const score  = match.score  as Score;
  const clock  = match.clock  as Clock;
  const isLive = match.status === "live" || match.status === "halftime";
  const hasScore = isLive || match.status === "finished";
  const hasEvents = open && (match.events?.length ?? 0) > 0;

  return (
    <article
      className="bg-ink rounded-xl mb-2 cursor-pointer hover:bg-slate/60 transition-colors"
      onClick={() => setOpen(o => !o)}
      role="button"
      aria-expanded={open}
    >
      {/* Header row */}
      <div className="flex items-center gap-3 px-4 py-3">
        {/* Home */}
        <div className="flex items-center gap-2 flex-1 justify-end min-w-0">
          <span className="text-frost text-sm font-medium text-right truncate">
            {match.home_team?.name ?? "—"}
          </span>
          <TeamCrest team={match.home_team} />
        </div>

        {/* Score / time */}
        <div className="flex flex-col items-center gap-0.5 min-w-[72px]">
          {hasScore ? (
            <span className="text-frost text-xl font-bold tabular-nums leading-none">
              {score.home ?? 0}
              <span className="text-frost/30 mx-1.5">—</span>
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
          <span className="text-frost text-sm font-medium truncate">
            {match.away_team?.name ?? "—"}
          </span>
        </div>
      </div>

      {/* Events (expanded) */}
      {hasEvents && (
        <EventsTimeline
          events={match.events!}
          homeTeamId={match.home_team_id}
        />
      )}
    </article>
  );
}
