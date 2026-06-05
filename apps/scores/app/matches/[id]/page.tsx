import { notFound } from "next/navigation";
import type { Metadata } from "next";
import type { Match, MatchEvent, MatchEventType } from "@scout/shared/types";
import { fetchMatch } from "@/lib/api";
import { LiveDot } from "@/components/live-dot";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ id: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;
  const match = await fetchMatch(id);
  if (!match) return { title: "Partida | Scout" };
  const home = match.home_team?.name ?? "Casa";
  const away = match.away_team?.name ?? "Visitante";
  return { title: `${home} x ${away} | Scout` };
}

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

const EVENT_ICON: Partial<Record<MatchEventType, string>> = {
  goal: "⚽", own_goal: "⚽", penalty_goal: "⚽",
  yellow: "🟨", red: "🟥", sub: "↕",
  half_time: "—", full_time: "—",
};

function formatClock(clock: Clock): string {
  if (!clock?.elapsed) return "";
  return clock.added_time ? `${clock.elapsed}'+${clock.added_time}` : `${clock.elapsed}'`;
}

function MatchHeader({ match }: { match: Match }) {
  const score = match.score as Score;
  const clock = match.clock as Clock;
  const isLive = match.status === "live" || match.status === "halftime";

  return (
    <div className="bg-ink rounded-xl p-6 mb-6 text-center">
      <div className="flex items-center justify-between gap-4 mb-3">
        {/* Home */}
        <div className="flex-1 text-right">
          <p className="text-frost font-semibold text-lg">{match.home_team?.name}</p>
          <p className="text-frost/40 text-xs mt-0.5">{match.home_team?.abbr}</p>
        </div>

        {/* Score */}
        <div className="flex flex-col items-center gap-1">
          <span className="text-frost text-4xl font-bold tabular-nums tracking-tight">
            {score.home ?? 0}
            <span className="text-frost/20 mx-3">—</span>
            {score.away ?? 0}
          </span>
          {isLive && (
            <div className="flex items-center gap-1.5 text-signal text-sm">
              <LiveDot />
              <span className="font-mono">{formatClock(clock)}</span>
            </div>
          )}
          {match.status === "halftime" && (
            <span className="text-gold text-sm">Intervalo</span>
          )}
          {match.status === "finished" && (
            <span className="text-frost/40 text-sm">Encerrado</span>
          )}
        </div>

        {/* Away */}
        <div className="flex-1 text-left">
          <p className="text-frost font-semibold text-lg">{match.away_team?.name}</p>
          <p className="text-frost/40 text-xs mt-0.5">{match.away_team?.abbr}</p>
        </div>
      </div>
    </div>
  );
}

function Timeline({ events, homeId }: { events: MatchEvent[]; homeId: string }) {
  return (
    <div className="bg-ink rounded-xl p-4">
      <h2 className="text-frost/60 text-xs font-semibold uppercase tracking-widest mb-4">
        Timeline
      </h2>
      <div className="space-y-2">
        {events.map(e => {
          const isHome = e.team_id === homeId;
          const icon = EVENT_ICON[e.type] ?? "•";
          const clock = formatClock(e.clock_snapshot as Clock);
          const player = (e.payload?.player_name ?? "") as string;
          const assist = (e.payload?.assist ?? "") as string;

          // Meta-events (full_time, half_time) span the center
          if (e.type === "full_time" || e.type === "half_time") {
            return (
              <div key={e.id} className="flex justify-center">
                <span className="text-frost/30 text-xs px-3 py-0.5 border border-white/5 rounded-full">
                  {e.type === "half_time" ? "Intervalo" : "Fim de Jogo"}
                </span>
              </div>
            );
          }

          return (
            <div key={e.id} className={`grid grid-cols-2 gap-2 text-sm`}>
              {isHome ? (
                <>
                  <div className="flex items-center gap-1.5 justify-end">
                    <div className="text-right">
                      {player && <span className="text-frost">{player}</span>}
                      {assist && <span className="text-frost/40 text-xs block">Assistência: {assist}</span>}
                    </div>
                    <span>{icon}</span>
                    <span className="text-frost/40 font-mono text-xs w-10 shrink-0">{clock}</span>
                  </div>
                  <div />
                </>
              ) : (
                <>
                  <div />
                  <div className="flex items-center gap-1.5">
                    <span className="text-frost/40 font-mono text-xs w-10 shrink-0">{clock}</span>
                    <span>{icon}</span>
                    <div>
                      {player && <span className="text-frost">{player}</span>}
                      {assist && <span className="text-frost/40 text-xs block">Assistência: {assist}</span>}
                    </div>
                  </div>
                </>
              )}
            </div>
          );
        })}
        {events.length === 0 && (
          <p className="text-frost/30 text-sm text-center py-4">
            Sem eventos registrados.
          </p>
        )}
      </div>
    </div>
  );
}

export default async function MatchPage({ params }: Props) {
  const { id } = await params;
  const match = await fetchMatch(id);
  if (!match) notFound();

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      <MatchHeader match={match} />
      <Timeline events={match.events ?? []} homeId={match.home_team_id} />
    </main>
  );
}
