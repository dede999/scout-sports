import Link from "next/link";
import type { Metadata } from "next";
import type { TopScorer, TopCard, Match, Standing } from "@scout/shared/types";
import {
  fetchCompetitionSeason,
  fetchStandings,
  fetchTopScorers,
  fetchTopCards,
  fetchMatches,
  fetchRounds,
} from "@/lib/api";
import { StandingsTable } from "@/components/standings-table";
import { MatchCard } from "@/components/match-card";
import { KnockoutView } from "@/components/knockout-view";
import { SeasonDropdown } from "@/components/season-dropdown";
import { formatSeasonLabel } from "@/lib/format";
import { notFound } from "next/navigation";

export const dynamic = "force-dynamic";

type PageTab = "standings" | "bracket" | "stats";
type Props = { params: Promise<{ slug: string; season: string }>; searchParams: Promise<{ tab?: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug, season } = await params;
  const cs = await fetchCompetitionSeason(slug, Number(season));
  if (!cs) return { title: "Competição | Scout" };
  const label = formatSeasonLabel(Number(season), cs.country_code);
  return { title: `${cs.name} ${label} | Scout` };
}

// ─── Flag emoji helper ────────────────────────────────────────────────────────

const ALPHA3: Record<string, string> = {
  BRA: "BR", ARG: "AR", URY: "UY", COL: "CO", CHI: "CL", MEX: "MX",
  USA: "US", CAN: "CA", GBR: "GB", ESP: "ES", DEU: "DE", FRA: "FR",
  ITA: "IT", PRT: "PT", NLD: "NL",
};

function countryFlag(code?: string): string {
  if (!code) return "";
  const alpha2 = code.length === 3 ? (ALPHA3[code.toUpperCase()] ?? code.slice(0, 2)) : code;
  if (alpha2.length !== 2) return "";
  return String.fromCodePoint(...[...alpha2.toUpperCase()].map(c => 0x1F1E6 - 65 + c.charCodeAt(0)));
}

// ─── Row / section components ─────────────────────────────────────────────────

function ScorerRow({ sc, rank }: { sc: TopScorer; rank: number }) {
  const primary = sc.team_colors?.primary ?? "#555";
  return (
    <div className="flex items-center gap-3 py-2.5 border-b border-white/5 last:border-0">
      <span className="text-frost/30 text-xs tabular-nums w-5 text-right shrink-0">{rank}</span>
      <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: primary }} />
      <div className="flex-1 min-w-0">
        <p className="text-frost text-sm font-medium truncate leading-none">{sc.athlete_name}</p>
        {sc.team_name && (
          <p className="text-frost/35 text-xs mt-0.5 truncate">{sc.team_name}</p>
        )}
      </div>
      <div className="flex items-center gap-3 shrink-0">
        <span className="text-frost font-bold text-sm tabular-nums w-5 text-right">{sc.goals}</span>
        {sc.assists > 0 && (
          <span className="text-frost/40 text-xs tabular-nums w-4 text-right">{sc.assists}a</span>
        )}
      </div>
    </div>
  );
}

function AssistRow({ sc, rank }: { sc: TopScorer; rank: number }) {
  const primary = sc.team_colors?.primary ?? "#555";
  return (
    <div className="flex items-center gap-3 py-2.5 border-b border-white/5 last:border-0">
      <span className="text-frost/30 text-xs tabular-nums w-5 text-right shrink-0">{rank}</span>
      <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: primary }} />
      <div className="flex-1 min-w-0">
        <p className="text-frost text-sm font-medium truncate leading-none">{sc.athlete_name}</p>
        {sc.team_name && (
          <p className="text-frost/35 text-xs mt-0.5 truncate">{sc.team_name}</p>
        )}
      </div>
      <span className="text-frost font-bold text-sm tabular-nums w-5 text-right shrink-0">{sc.assists}</span>
    </div>
  );
}

function CardRow({ tc, rank }: { tc: TopCard; rank: number }) {
  const primary = tc.team_colors?.primary ?? "#555";
  return (
    <div className="flex items-center gap-3 py-2.5 border-b border-white/5 last:border-0">
      <span className="text-frost/30 text-xs tabular-nums w-5 text-right shrink-0">{rank}</span>
      <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: primary }} />
      <div className="flex-1 min-w-0">
        <p className="text-frost text-sm font-medium truncate leading-none">{tc.athlete_name}</p>
        {tc.team_name && (
          <p className="text-frost/35 text-xs mt-0.5 truncate">{tc.team_name}</p>
        )}
      </div>
      <div className="flex items-center gap-2 shrink-0">
        {tc.yellow_cards > 0 && (
          <span className="flex items-center gap-1">
            <span className="inline-block w-2.5 h-3.5 rounded-[2px] bg-gold" />
            <span className="text-frost/60 text-xs tabular-nums">{tc.yellow_cards}</span>
          </span>
        )}
        {tc.red_cards > 0 && (
          <span className="flex items-center gap-1">
            <span className="inline-block w-2.5 h-3.5 rounded-[2px] bg-alert" />
            <span className="text-frost/60 text-xs tabular-nums">{tc.red_cards}</span>
          </span>
        )}
      </div>
    </div>
  );
}

function SideSection({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="bg-ink rounded-xl px-4 py-4">
      <h3 className="text-frost/50 text-xs font-semibold uppercase tracking-wider mb-3">{title}</h3>
      {children}
    </div>
  );
}

// ─── Stat highlights ──────────────────────────────────────────────────────────

type HighlightStat = {
  label: string; teamName: string; teamColor: string; value: number; unit: string;
};

function computeHighlights(standings: Standing[]): HighlightStat[] {
  const played = standings.filter(s => s.played >= 3);
  if (played.length === 0) return [];
  const pick = (arr: typeof played, key: keyof Standing, dir: "max" | "min") =>
    arr.reduce((best, s) => {
      const bv = best[key] as number;
      const sv = s[key] as number;
      return dir === "max" ? (sv > bv ? s : best) : (sv < bv ? s : best);
    });
  const color = (s: Standing) =>
    (s.team?.colors as { primary?: string } | undefined)?.primary ?? "#6B7280";
  const bestAttack  = pick(played, "goals_for",    "max");
  const bestDefense = pick(played, "goals_against", "min");
  const mostWins    = pick(played, "wins",          "max");
  const bestDiff    = pick(played, "goal_diff",     "max");
  return [
    { label: "Melhor ataque",  teamName: bestAttack.team?.name  ?? "—", teamColor: color(bestAttack),  value: bestAttack.goals_for,     unit: "gols" },
    { label: "Melhor defesa",  teamName: bestDefense.team?.name ?? "—", teamColor: color(bestDefense), value: bestDefense.goals_against, unit: "sofridos" },
    { label: "Mais vitórias",  teamName: mostWins.team?.name    ?? "—", teamColor: color(mostWins),    value: mostWins.wins,             unit: "vitórias" },
    { label: "Maior saldo",    teamName: bestDiff.team?.name    ?? "—", teamColor: color(bestDiff),    value: bestDiff.goal_diff,        unit: "de saldo" },
  ];
}

function StatHighlights({ standings }: { standings: Standing[] }) {
  const highlights = computeHighlights(standings);
  if (highlights.length === 0) return null;
  return (
    <SideSection title="Destaques da temporada">
      <div className="grid grid-cols-2 gap-px bg-white/5 rounded-lg overflow-hidden">
        {highlights.map(h => (
          <div key={h.label} className="bg-ink px-3 py-3">
            <p className="text-frost/40 text-[10px] uppercase tracking-wider font-medium mb-1.5 leading-none">
              {h.label}
            </p>
            <div className="flex items-center gap-1.5">
              <span className="w-2 h-2 rounded-full shrink-0" style={{ backgroundColor: h.teamColor }} />
              <span className="text-frost text-sm font-medium truncate flex-1">{h.teamName}</span>
            </div>
            <p className="mt-1.5 tabular-nums">
              <span className="text-frost text-xl font-bold">{h.value}</span>
              <span className="text-frost/35 text-xs ml-1">{h.unit}</span>
            </p>
          </div>
        ))}
      </div>
    </SideSection>
  );
}

// ─── Stats tab ────────────────────────────────────────────────────────────────

function StatsTab({ scorers, cards, standings }: {
  scorers: TopScorer[]; cards: TopCard[]; standings: Standing[];
}) {
  const assistsRanked = [...scorers].filter(s => s.assists > 0).sort((a, b) => b.assists - a.assists);

  const uniqueTeams = [
    ...new Map(
      standings
        .map(s => s.team)
        .filter((t): t is NonNullable<Standing["team"]> => !!t)
        .map(t => [t.id, t])
    ).values(),
  ];

  const hasData = scorers.length > 0 || cards.length > 0 || uniqueTeams.length > 0;

  if (!hasData) {
    return (
      <p className="text-frost/30 text-sm text-center py-16">
        Estatísticas não disponíveis para esta temporada.
      </p>
    );
  }

  return (
    <div className="space-y-10">
      {(scorers.length > 0 || assistsRanked.length > 0 || cards.length > 0) && (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6">
          {scorers.length > 0 && (
            <SideSection title="Artilheiros">
              {scorers.slice(0, 15).map((sc, i) => (
                <ScorerRow key={sc.athlete_id} sc={sc} rank={i + 1} />
              ))}
            </SideSection>
          )}
          {assistsRanked.length > 0 && (
            <SideSection title="Assistências">
              {assistsRanked.slice(0, 15).map((sc, i) => (
                <AssistRow key={sc.athlete_id} sc={sc} rank={i + 1} />
              ))}
            </SideSection>
          )}
          {cards.length > 0 && (
            <SideSection title="Disciplinar">
              {cards.map((tc, i) => (
                <CardRow key={tc.athlete_id} tc={tc} rank={i + 1} />
              ))}
            </SideSection>
          )}
        </div>
      )}

      {uniqueTeams.length > 0 && (
        <section>
          <h2 className="text-frost/50 text-xs font-semibold uppercase tracking-wider mb-4 px-1">
            Participantes — {uniqueTeams.length} times
          </h2>
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-2">
            {uniqueTeams.map(t => {
              const color = (t.colors as { primary?: string })?.primary ?? "#6B7280";
              return (
                <div key={t.id} className="bg-ink rounded-xl px-3 py-3 flex items-center gap-2.5">
                  <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: color }} />
                  <span className="text-frost/80 text-sm truncate">{t.name}</span>
                </div>
              );
            })}
          </div>
        </section>
      )}
    </div>
  );
}

// ─── Pre-tournament upcoming fixtures ─────────────────────────────────────────

function parseGroupLabel(round: string): string | null {
  const m = round.match(/Group\s+(?:Stage\s*[-–]\s*)?([A-L])\b/i);
  if (m) return `Grupo ${m[1].toUpperCase()}`;
  return null;
}

function groupByGroup(matches: Match[]): { groupLabel: string; matches: Match[] }[] | null {
  const hasGroups = matches.some(m => m.round && parseGroupLabel(m.round));
  if (!hasGroups) return null;
  const map = new Map<string, Match[]>();
  for (const m of matches) {
    const label = (m.round && parseGroupLabel(m.round)) ?? "Outros";
    const arr = map.get(label) ?? [];
    arr.push(m);
    map.set(label, arr);
  }
  return [...map.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([groupLabel, ms]) => ({
      groupLabel,
      matches: ms.slice().sort(
        (a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime()
      ),
    }));
}

function groupByDate(matches: Match[]): { dateStr: string; matches: Match[] }[] {
  const map = new Map<string, Match[]>();
  for (const m of matches) {
    const d = m.scheduled_at.slice(0, 10);
    const arr = map.get(d) ?? [];
    arr.push(m);
    map.set(d, arr);
  }
  return [...map.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([dateStr, ms]) => ({ dateStr, matches: ms }));
}

function formatDateLabel(dateStr: string): string {
  const [y, mo, d] = dateStr.split("-").map(Number);
  return new Date(y, mo - 1, d).toLocaleDateString("pt-BR", {
    weekday: "long", day: "numeric", month: "long",
  });
}

function UpcomingFixtures({ matches }: { matches: Match[] }) {
  const byGroup = groupByGroup(matches);
  if (byGroup) {
    return (
      <div className="space-y-6">
        <p className="text-frost/40 text-sm px-1">{matches.length} partidas agendadas</p>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {byGroup.map(({ groupLabel, matches: gm }) => (
            <div key={groupLabel} className="bg-ink rounded-xl overflow-hidden">
              <div className="px-4 py-2.5 border-b border-white/5">
                <span className="text-frost/60 text-xs font-semibold uppercase tracking-wider">
                  {groupLabel}
                </span>
              </div>
              <div className="divide-y divide-white/5">
                {gm.map(m => <MatchCard key={m.id} match={m} plain />)}
              </div>
            </div>
          ))}
        </div>
      </div>
    );
  }
  const days = groupByDate(matches);
  return (
    <div className="space-y-6">
      <p className="text-frost/40 text-sm px-1">{matches.length} partidas agendadas</p>
      {days.map(({ dateStr, matches: dayMatches }) => (
        <div key={dateStr}>
          <p className="text-frost/30 text-xs font-semibold uppercase tracking-wider mb-2 px-1 capitalize">
            {formatDateLabel(dateStr)}
          </p>
          <div className="bg-ink rounded-xl overflow-hidden divide-y divide-white/5">
            {dayMatches.map(m => <MatchCard key={m.id} match={m} plain />)}
          </div>
        </div>
      ))}
    </div>
  );
}

// ─── Page ─────────────────────────────────────────────────────────────────────

export default async function CompetitionPage({ params, searchParams }: Props) {
  const { slug, season: seasonStr } = await params;
  const { tab } = await searchParams;
  const season = Number(seasonStr);

  if (!season) notFound();

  const [cs, scorers, cards] = await Promise.all([
    fetchCompetitionSeason(slug, season),
    fetchTopScorers(slug, season, 20),
    fetchTopCards(slug, season, 15),
  ]);

  if (!cs) notFound();

  const [standings, rounds] = await Promise.all([
    fetchStandings(cs.stage_id),
    fetchRounds(slug, season),
  ]);

  const isGroupStage   = standings.some(s => s.group_name);
  const seasonStarted  =
    cs.matches_with_score > 0 ||
    standings.some(s => s.played > 0);
  const showStandings  = seasonStarted && standings.length > 0;
  const hasLeagueTable = showStandings && !isGroupStage;
  const hasBracket     = rounds.length > 0;

  // Resolve active tab from URL param, falling back to the most relevant tab.
  const activeTab: PageTab =
    tab === "bracket" && hasBracket  ? "bracket"   :
    tab === "grupos"  && isGroupStage ? "standings" :
    tab === "stats"                   ? "stats"     :
    hasLeagueTable                    ? "standings" :
    isGroupStage                      ? "standings" :
    hasBracket                        ? "bracket"   :
    "stats";

  // Fetch upcoming for main content (large if pre-tournament) and recent for aside
  const [upcomingFixtures, recentMatches] = await Promise.all([
    fetchMatches({
      competition_id: cs.id,
      status: "scheduled",
      order: "asc",
      limit: seasonStarted ? 6 : 48,
    }),
    fetchMatches({
      competition_id: cs.id,
      status: "finished",
      order: "desc",
      limit: 6,
    }),
  ]);

  const flag        = countryFlag(cs.country_code);
  const seasonLabel = formatSeasonLabel(season, cs.country_code);
  const teamCount   = new Set(standings.map(s => s.team_id)).size;

  const dataIncomplete =
    cs.matches_expected > 0 &&
    cs.matches_with_score > 0 &&
    cs.matches_with_score < cs.matches_expected * 0.95;
  const completionPct = cs.matches_expected > 0
    ? Math.round((cs.matches_with_score / cs.matches_expected) * 100)
    : 100;
  const eventsMissing =
    cs.matches_with_score > 0 &&
    cs.matches_with_events < cs.matches_with_score;
  const eventsMissingCount = cs.matches_with_score - cs.matches_with_events;

  const mainContent =
    activeTab === "stats" ? (
      <StatsTab scorers={scorers} cards={cards} standings={standings} />
    ) : activeTab === "bracket" ? (
      <KnockoutView rounds={rounds} />
    ) : !showStandings && upcomingFixtures.length > 0 ? (
      <UpcomingFixtures matches={upcomingFixtures} />
    ) : !showStandings ? (
      <div className="py-12 flex flex-col items-center gap-2 text-center">
        <p className="text-frost/40 text-sm">Temporada ainda não iniciada.</p>
        <p className="text-frost/25 text-xs">A classificação aparece após a primeira rodada.</p>
      </div>
    ) : isGroupStage ? (
      <StandingsTable standings={standings} layout="grid" />
    ) : (
      <StandingsTable standings={standings} />
    );

  return (
    <main className="max-w-7xl mx-auto px-4 py-8 space-y-8">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2 text-frost/40 text-sm">
        <Link href="/" className="hover:text-frost transition-colors">Início</Link>
        <span>/</span>
        <span className="text-frost/60">{cs.name}</span>
      </div>

      {/* Hero */}
      <div className="relative bg-ink rounded-2xl overflow-hidden">
        <div className="absolute inset-0 bg-gradient-to-br from-signal/8 via-transparent to-transparent pointer-events-none" />
        <div className="relative px-6 py-8 sm:py-10 flex flex-col sm:flex-row sm:items-center gap-6">
          <div className="flex-1 min-w-0">
            {flag && (
              <span className="text-4xl leading-none block mb-3">{flag}</span>
            )}
            <h1 className="text-frost text-3xl sm:text-4xl font-bold leading-tight">{cs.name}</h1>
            <div className="flex flex-wrap items-center gap-x-5 gap-y-2 mt-4">
              <span className="text-signal font-semibold text-xl tabular-nums">{seasonLabel}</span>
              {teamCount > 0 && (
                <span className="text-frost/45 text-sm">{teamCount} times</span>
              )}
              {cs.matches_with_score > 0 && (
                <span className="text-frost/45 text-sm">{cs.matches_with_score} partidas disputadas</span>
              )}
            </div>
          </div>
          {cs.seasons.length > 1 && (
            <div className="shrink-0">
              <SeasonDropdown
                key={season}
                slug={slug}
                current={season}
                seasons={cs.seasons}
                countryCode={cs.country_code}
              />
            </div>
          )}
        </div>
      </div>

      {/* Warnings */}
      {eventsMissing && (
        <div className="flex items-start gap-3 bg-white/5 border border-white/10 rounded-xl px-4 py-3 text-sm">
          <span className="text-frost/40 mt-0.5 shrink-0">ℹ</span>
          <span className="text-frost/50">
            Eventos de{" "}
            <span className="text-frost/70 font-medium">
              {eventsMissingCount} {eventsMissingCount === 1 ? "partida" : "partidas"}
            </span>{" "}
            não disponíveis — artilheiros e disciplinar podem estar incompletos.
          </span>
        </div>
      )}
      {dataIncomplete && (
        <div className="flex items-start gap-3 bg-gold/10 border border-gold/20 rounded-xl px-4 py-3 text-sm">
          <span className="text-gold mt-0.5 shrink-0">⚠</span>
          <div>
            <span className="text-gold font-medium">Dados incompletos</span>
            <span className="text-frost/50 ml-2">
              {cs.matches_with_score} de {cs.matches_expected} partidas importadas ({completionPct}%).
              A classificação pode não refletir a temporada completa.
            </span>
          </div>
        </div>
      )}

      {/* Two-column layout: tabs + aside */}
      <div className="grid grid-cols-1 lg:grid-cols-[1fr_360px] gap-8 items-start">
        {/* Main column */}
        <div className="space-y-6">
          {/* Tab bar */}
          <div className="flex gap-1.5 border-b border-white/8 pb-4">
            {(hasLeagueTable || isGroupStage) && (
              <Link
                href={`/competitions/${slug}/${season}${isGroupStage && !hasLeagueTable ? "?tab=grupos" : ""}`}
                className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                  activeTab === "standings"
                    ? "bg-signal text-carbon"
                    : "text-frost/50 hover:text-frost hover:bg-white/5"
                }`}
              >
                {isGroupStage ? (seasonStarted ? "Fase de Grupos" : "Calendário") : "Classificação"}
              </Link>
            )}
            {hasBracket && (
              <Link
                href={`/competitions/${slug}/${season}?tab=bracket`}
                className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                  activeTab === "bracket"
                    ? "bg-signal text-carbon"
                    : "text-frost/50 hover:text-frost hover:bg-white/5"
                }`}
              >
                Mata-Mata
              </Link>
            )}
            <Link
              href={`/competitions/${slug}/${season}?tab=stats`}
              className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                activeTab === "stats"
                  ? "bg-signal text-carbon"
                  : "text-frost/50 hover:text-frost hover:bg-white/5"
              }`}
            >
              Estatísticas
            </Link>
          </div>

          {/* Tab content */}
          {mainContent}
        </div>

        {/* Aside */}
        <aside className="sticky top-8 self-start space-y-8">
          {recentMatches.length > 0 && (
            <div>
              <h3 className="text-frost/45 text-xs font-semibold uppercase tracking-wider mb-3 px-1">
                Últimas Partidas
              </h3>
              <div className="space-y-2">
                {recentMatches.map(m => (
                  <MatchCard key={m.id} match={m} compact />
                ))}
              </div>
            </div>
          )}

          {upcomingFixtures.length > 0 && standings.length > 0 && (
            <div>
              <h3 className="text-frost/45 text-xs font-semibold uppercase tracking-wider mb-3 px-1">
                Próximas Partidas
              </h3>
              <div className="space-y-2">
                {upcomingFixtures.map(m => (
                  <MatchCard key={m.id} match={m} compact />
                ))}
              </div>
            </div>
          )}

          <StatHighlights standings={standings} />
        </aside>
      </div>
    </main>
  );
}
