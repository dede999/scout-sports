import Link from "next/link";
import type { Metadata } from "next";
import type { TopScorer, TopCard } from "@scout/shared/types";
import {
  fetchCompetitionSeason,
  fetchStandings,
  fetchTopScorers,
  fetchTopCards,
} from "@/lib/api";
import { StandingsTable } from "@/components/standings-table";
import { notFound } from "next/navigation";

export const dynamic = "force-dynamic";

type Props = { params: Promise<{ slug: string; season: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug, season } = await params;
  const cs = await fetchCompetitionSeason(slug, Number(season));
  if (!cs) return { title: "Competição | Scout" };
  return { title: `${cs.name} ${season} | Scout` };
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

// ─── Side panel components ────────────────────────────────────────────────────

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
    <div className="bg-ink rounded-xl px-4 py-3">
      <h2 className="text-frost/50 text-xs font-semibold uppercase tracking-wider mb-1">{title}</h2>
      {children}
    </div>
  );
}

// ─── Season picker ────────────────────────────────────────────────────────────

function SeasonPicker({ slug, current, seasons }: { slug: string; current: number; seasons: number[] }) {
  // Always show the 7 most recent seasons + the current one (if not already in that set).
  const recent = seasons.slice(0, 7);
  const visible = recent.includes(current) ? recent : [...recent, current].sort((a, b) => b - a);
  return (
    <div className="flex flex-wrap gap-1.5">
      {visible.map(y => (
        <Link
          key={y}
          href={`/competitions/${slug}/${y}`}
          className={`px-3 py-1 rounded-lg text-sm font-medium transition-colors ${
            y === current
              ? "bg-signal text-carbon"
              : "bg-white/5 text-frost/60 hover:bg-white/10 hover:text-frost"
          }`}
        >
          {y}
        </Link>
      ))}
    </div>
  );
}

// ─── Page ─────────────────────────────────────────────────────────────────────

export default async function CompetitionPage({ params }: Props) {
  const { slug, season: seasonStr } = await params;
  const season = Number(seasonStr);

  if (!season) notFound();

  const [cs, scorers, cards] = await Promise.all([
    fetchCompetitionSeason(slug, season),
    fetchTopScorers(slug, season, 20),
    fetchTopCards(slug, season, 10),
  ]);

  if (!cs) notFound();

  const standings = await fetchStandings(cs.stage_id);

  const flag = countryFlag(cs.country_code);

  // Data completeness: warn when < 95% of expected matches were imported.
  // api-football doesn't always have 100% of historical fixtures.
  const dataIncomplete =
    cs.matches_expected > 0 &&
    cs.matches_with_score < cs.matches_expected * 0.95;
  const completionPct = cs.matches_expected > 0
    ? Math.round((cs.matches_with_score / cs.matches_expected) * 100)
    : 100;

  return (
    <main className="max-w-6xl mx-auto px-4 py-6">
      {/* Header */}
      <div className="mb-5">
        <div className="flex items-center gap-2 text-frost/40 text-sm mb-3">
          <Link href="/" className="hover:text-frost transition-colors">Início</Link>
          <span>/</span>
          <span className="text-frost/60">{cs.name}</span>
        </div>

        <div className="flex flex-col sm:flex-row sm:items-end gap-4">
          <div>
            <h1 className="text-frost text-2xl font-bold leading-tight">
              {flag && <span className="mr-2">{flag}</span>}
              {cs.name}
            </h1>
            <p className="text-frost/40 text-sm mt-1">Temporada {season}</p>
          </div>

          {cs.seasons.length > 1 && (
            <div className="sm:ml-auto">
              <SeasonPicker slug={slug} current={season} seasons={cs.seasons} />
            </div>
          )}
        </div>
      </div>

      {/* Incomplete data warning */}
      {dataIncomplete && (
        <div className="flex items-start gap-3 bg-gold/10 border border-gold/20 rounded-xl px-4 py-3 mb-5 text-sm">
          <span className="text-gold mt-0.5 shrink-0">⚠</span>
          <div>
            <span className="text-gold font-medium">Dados incompletos</span>
            <span className="text-frost/50 ml-2">
              {cs.matches_with_score} de {cs.matches_expected} partidas importadas ({completionPct}%).
              A classificação pode não refletir a temporada completa.
              A fonte de dados não disponibilizou todas as partidas deste ano.
            </span>
          </div>
        </div>
      )}

      {/* Body — 2 columns on large screens */}
      <div className="grid grid-cols-1 lg:grid-cols-[1fr_300px] gap-6 items-start">

        {/* Left: standings */}
        <div>
          <h2 className="text-frost/50 text-xs font-semibold uppercase tracking-wider mb-3 px-1">
            Classificação
          </h2>
          <StandingsTable standings={standings} />
        </div>

        {/* Right: stats panels */}
        <div className="flex flex-col gap-4">

          {scorers.length > 0 && (
            <SideSection title="Artilheiros">
              {scorers.slice(0, 10).map((sc, i) => (
                <ScorerRow key={sc.athlete_id} sc={sc} rank={i + 1} />
              ))}
              {scorers.length > 10 && (
                <p className="text-frost/30 text-xs text-center pt-2">
                  +{scorers.length - 10} jogadores
                </p>
              )}
            </SideSection>
          )}

          {cards.length > 0 && (
            <SideSection title="Disciplinar">
              {cards.map((tc, i) => (
                <CardRow key={tc.athlete_id} tc={tc} rank={i + 1} />
              ))}
            </SideSection>
          )}

          {scorers.length === 0 && cards.length === 0 && (
            <div className="bg-ink rounded-xl px-4 py-8 text-center">
              <p className="text-frost/30 text-sm">
                Estatísticas de jogadores não disponíveis para esta temporada.
              </p>
              <p className="text-frost/20 text-xs mt-1">
                Execute <code>--mode=events</code> para importar.
              </p>
            </div>
          )}
        </div>
      </div>
    </main>
  );
}
