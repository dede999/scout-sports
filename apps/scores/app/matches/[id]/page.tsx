import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import type { Match, MatchEvent, MatchEventType, Team } from "@scout/shared/types";
import { fetchMatch } from "@/lib/api";
import { LiveDot } from "@/components/live-dot";
import { MatchDetailTabs } from "@/components/match-detail/tabs";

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

// ─── Shared helpers ────────────────────────────────────────────────────────────

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

function formatClock(clock: Clock): string {
  if (!clock?.elapsed) return "";
  return clock.added_time
    ? `${clock.elapsed}'+${clock.added_time}`
    : `${clock.elapsed}'`;
}

// ─── Header ────────────────────────────────────────────────────────────────────

function TeamBlock({ team, align }: { team?: Team; align: "left" | "right" }) {
  const primary = (team?.colors as { primary?: string } | undefined)?.primary ?? "#555";
  return (
    <div className={`flex-1 flex flex-col ${align === "right" ? "items-start" : "items-end"} gap-1`}>
      <div className="flex items-center gap-2">
        {align === "right" && (
          <span className="w-3 h-3 rounded-full shrink-0" style={{ backgroundColor: primary }} />
        )}
        <span className="text-frost font-semibold text-base leading-tight text-right">
          {team?.name ?? "—"}
        </span>
        {align === "left" && (
          <span className="w-3 h-3 rounded-full shrink-0" style={{ backgroundColor: primary }} />
        )}
      </div>
      <span className="text-frost/30 text-xs">{team?.abbr}</span>
    </div>
  );
}

function MatchHeader({ match }: { match: Match }) {
  const score = match.score as Score;
  const clock = match.clock as Clock;
  const isLive = match.status === "live" || match.status === "halftime";

  return (
    <div className="bg-ink rounded-xl p-6 mb-4">
      <div className="flex items-center gap-4">
        <TeamBlock team={match.home_team} align="left" />

        <div className="flex flex-col items-center gap-1 shrink-0">
          {(isLive || match.status === "finished") ? (
            <span className="text-frost text-4xl font-bold tabular-nums tracking-tight">
              {score.home ?? 0}
              <span className="text-frost/20 mx-2.5">—</span>
              {score.away ?? 0}
            </span>
          ) : (
            <span className="text-frost/50 text-lg font-mono">
              {new Date(match.scheduled_at).toLocaleTimeString("pt-BR", {
                hour: "2-digit", minute: "2-digit",
              })}
            </span>
          )}

          {match.status === "live" && (
            <div className="flex items-center gap-1.5 text-signal text-sm">
              <LiveDot />
              <span className="font-mono text-xs">{formatClock(clock)}</span>
            </div>
          )}
          {match.status === "halftime" && (
            <span className="text-gold text-xs font-medium">Intervalo</span>
          )}
          {match.status === "finished" && (
            <span className="text-frost/30 text-xs">Encerrado</span>
          )}
          {match.status === "scheduled" && (
            <span className="text-frost/30 text-xs">
              {new Date(match.scheduled_at).toLocaleDateString("pt-BR", {
                day: "2-digit", month: "short",
              })}
            </span>
          )}
        </div>

        <TeamBlock team={match.away_team} align="right" />
      </div>
    </div>
  );
}

// ─── Timeline tab ──────────────────────────────────────────────────────────────

const EVENT_ICON: Partial<Record<MatchEventType, string>> = {
  goal: "⚽", own_goal: "⚽", penalty_goal: "⚽",
  yellow: "🟨", red: "🟥", sub: "↕",
};

function EventEntry({
  event,
  isHome,
}: {
  event: MatchEvent;
  isHome: boolean;
}) {
  const icon = EVENT_ICON[event.type] ?? "•";
  const clock = formatClock(event.clock_snapshot as Clock);
  const player = (event.payload?.player_name ?? "") as string;
  const assist = (event.payload?.assist ?? "") as string;

  return (
    <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2 text-sm min-h-[36px]">
      {/* Home side */}
      <div className={`flex items-center gap-1.5 ${isHome ? "justify-end" : ""}`}>
        {isHome && (
          <>
            <div className="text-right">
              {player && <p className="text-frost text-sm leading-tight">{player}</p>}
              {assist && <p className="text-frost/40 text-xs">Ass: {assist}</p>}
            </div>
            <span className="text-base">{icon}</span>
          </>
        )}
      </div>

      {/* Center clock */}
      <span className="text-frost/30 font-mono text-xs text-center w-12 shrink-0">{clock}</span>

      {/* Away side */}
      <div className={`flex items-center gap-1.5 ${!isHome ? "" : ""}`}>
        {!isHome && (
          <>
            <span className="text-base">{icon}</span>
            <div>
              {player && <p className="text-frost text-sm leading-tight">{player}</p>}
              {assist && <p className="text-frost/40 text-xs">Ass: {assist}</p>}
            </div>
          </>
        )}
      </div>
    </div>
  );
}

function Timeline({ events, homeId }: { events: MatchEvent[]; homeId: string }) {
  const filtered = events.filter(e => e.type !== "full_time");

  if (filtered.length === 0) {
    return (
      <div className="bg-ink rounded-xl p-6 text-center">
        <p className="text-frost/30 text-sm">Sem eventos registrados.</p>
      </div>
    );
  }

  return (
    <div className="bg-ink rounded-xl overflow-hidden">
      {/* Column headers */}
      <div className="grid grid-cols-[1fr_auto_1fr] px-4 py-2 border-b border-white/5">
        <p className="text-frost/30 text-xs font-medium text-right">
          {/* home team abbr shown by caller */}
        </p>
        <span className="w-12" />
        <p className="text-frost/30 text-xs font-medium" />
      </div>

      <div className="divide-y divide-white/5">
        {filtered.map(e => {
          if (e.type === "half_time") {
            return (
              <div key={e.id} className="flex justify-center py-2.5">
                <span className="text-frost/20 text-xs px-4 py-0.5 border border-white/10 rounded-full">
                  Intervalo
                </span>
              </div>
            );
          }
          return (
            <div key={e.id} className="px-4 py-2">
              <EventEntry event={e} isHome={e.team_id === homeId} />
            </div>
          );
        })}
      </div>
    </div>
  );
}

// ─── Stats tab ─────────────────────────────────────────────────────────────────

type TeamStat = { home: number; away: number };

interface FootballStats {
  possession?:      TeamStat;
  shots?:           TeamStat;
  shots_on_target?: TeamStat;
  corners?:         TeamStat;
  fouls?:           TeamStat;
  yellow_cards?:    TeamStat;
  offsides?:        TeamStat;
  saves?:           TeamStat;
}

function StatBar({
  label,
  stat,
  homeColor,
  awayColor,
  suffix = "",
}: {
  label: string;
  stat: TeamStat;
  homeColor: string;
  awayColor: string;
  suffix?: string;
}) {
  const total = stat.home + stat.away;
  const homePct = total > 0 ? Math.round((stat.home / total) * 100) : 50;
  const awayPct = 100 - homePct;

  return (
    <div>
      <div className="flex items-center justify-between mb-1">
        <span className="text-frost text-sm font-semibold tabular-nums w-10 text-right">
          {stat.home}{suffix}
        </span>
        <span className="text-frost/40 text-xs flex-1 text-center px-3">{label}</span>
        <span className="text-frost text-sm font-semibold tabular-nums w-10">
          {stat.away}{suffix}
        </span>
      </div>
      <div className="flex h-1 rounded-full overflow-hidden mb-4">
        <div
          style={{ width: `${homePct}%`, backgroundColor: homeColor }}
          className="transition-all duration-500"
        />
        <div
          style={{ width: `${awayPct}%`, backgroundColor: awayColor }}
          className="transition-all duration-500"
        />
      </div>
    </div>
  );
}

function MatchStats({
  match,
}: {
  match: Match;
}) {
  const raw = match.stats as FootballStats | null | undefined;
  const homeColor =
    (match.home_team?.colors as { primary?: string } | undefined)?.primary ?? "#378ADD";
  const awayColor =
    (match.away_team?.colors as { primary?: string } | undefined)?.primary ?? "#C084FC";

  if (!raw || Object.keys(raw).length === 0) {
    return (
      <div className="bg-ink rounded-xl p-6 text-center">
        <p className="text-frost/30 text-sm">Estatísticas indisponíveis.</p>
      </div>
    );
  }

  const rows: { label: string; key: keyof FootballStats; suffix?: string }[] = [
    { label: "Posse de Bola",    key: "possession",      suffix: "%" },
    { label: "Chutes",           key: "shots" },
    { label: "Chutes a Gol",     key: "shots_on_target" },
    { label: "Escanteios",       key: "corners" },
    { label: "Faltas",           key: "fouls" },
    { label: "Cartões Amarelos", key: "yellow_cards" },
    { label: "Impedimentos",     key: "offsides" },
    { label: "Defesas",          key: "saves" },
  ];

  const available = rows.filter(r => raw[r.key] !== undefined);

  return (
    <div className="bg-ink rounded-xl p-5">
      {/* Team names */}
      <div className="flex items-center justify-between mb-5">
        <div className="flex items-center gap-2">
          <span className="w-2.5 h-2.5 rounded-full" style={{ backgroundColor: homeColor }} />
          <span className="text-frost/60 text-xs font-medium">{match.home_team?.name}</span>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-frost/60 text-xs font-medium">{match.away_team?.name}</span>
          <span className="w-2.5 h-2.5 rounded-full" style={{ backgroundColor: awayColor }} />
        </div>
      </div>

      {available.map(r => (
        <StatBar
          key={r.key}
          label={r.label}
          stat={raw[r.key]!}
          homeColor={homeColor}
          awayColor={awayColor}
          suffix={r.suffix}
        />
      ))}
    </div>
  );
}

// ─── Page ──────────────────────────────────────────────────────────────────────

export default async function MatchPage({ params }: Props) {
  const { id } = await params;
  const match = await fetchMatch(id);
  if (!match) notFound();

  return (
    <main className="max-w-3xl mx-auto px-4 py-6">
      <Link
        href="/"
        className="inline-block text-frost/40 hover:text-frost text-sm transition-colors mb-4"
      >
        ← Hoje
      </Link>

      <MatchHeader match={match} />

      <MatchDetailTabs
        timeline={
          <Timeline events={match.events ?? []} homeId={match.home_team_id} />
        }
        stats={<MatchStats match={match} />}
      />
    </main>
  );
}
