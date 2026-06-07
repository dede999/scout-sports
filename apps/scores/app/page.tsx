import Link from "next/link";
import { fetchMatches } from "@/lib/api";
import { MatchCard } from "@/components/match-card";
import type { Match, CompetitionMeta } from "@scout/shared/types";

export const dynamic = "force-dynamic";

type Props = { searchParams: Promise<{ date?: string }> };

// ─── Helpers ──────────────────────────────────────────────────────────────────

function todayStr(): string {
  return new Date().toISOString().slice(0, 10);
}

function addDays(dateStr: string, n: number): string {
  const [y, m, d] = dateStr.split("-").map(Number);
  const dt = new Date(y, m - 1, d + n);
  return dt.toISOString().slice(0, 10);
}

function formatDateLabel(dateStr: string): string {
  const [y, m, d] = dateStr.split("-").map(Number);
  return new Date(y, m - 1, d).toLocaleDateString("pt-BR", {
    weekday: "long", day: "numeric", month: "long", year: "numeric",
  });
}

function formatDateShort(dateStr: string): string {
  const [y, m, d] = dateStr.split("-").map(Number);
  return new Date(y, m - 1, d).toLocaleDateString("pt-BR", {
    day: "numeric", month: "short",
  });
}

const ALPHA3_TO_ALPHA2: Record<string, string> = {
  BRA: "BR", ARG: "AR", URU: "UY", COL: "CO", CHI: "CL",
  PER: "PE", PAR: "PY", VEN: "VE", BOL: "BO", ECU: "EC",
  ENG: "GB", ESP: "ES", FRA: "FR", DEU: "DE", ITA: "IT",
  PRT: "PT", NLD: "NL", BEL: "BE", TUR: "TR", USA: "US",
};

function countryFlag(code?: string): string {
  if (!code) return "";
  const a2 = code.length === 2 ? code : (ALPHA3_TO_ALPHA2[code.toUpperCase()] ?? "");
  if (!a2) return "";
  return a2.toUpperCase().replace(/[A-Z]/g, c =>
    String.fromCodePoint(c.charCodeAt(0) + 127397)
  );
}

function liveCount(matches: Match[]): number {
  return matches.filter(m => m.status === "live" || m.status === "halftime").length;
}

// ─── Grouping ─────────────────────────────────────────────────────────────────

type CompGroup = {
  competition: CompetitionMeta;
  stageId: string;
  season: number;
  matches: Match[];
};

function groupMatches(matches: Match[]): CompGroup[] {
  const map = new Map<string, CompGroup>();
  for (const m of matches) {
    const g = map.get(m.competition_id);
    if (g) {
      g.matches.push(m);
    } else {
      map.set(m.competition_id, {
        competition: m.competition ?? {
          id: m.competition_id,
          name: "Competição",
          slug: m.competition_id,
          tier: 99,
        },
        stageId: m.stage_id,
        season: new Date(m.scheduled_at).getFullYear(),
        matches: [m],
      });
    }
  }
  return [...map.values()].sort((a, b) => {
    const aLive = liveCount(a.matches) > 0 ? 0 : 1;
    const bLive = liveCount(b.matches) > 0 ? 0 : 1;
    if (aLive !== bLive) return aLive - bLive;
    if (a.competition.tier !== b.competition.tier) return a.competition.tier - b.competition.tier;
    return a.competition.name.localeCompare(b.competition.name, "pt-BR");
  });
}

// ─── Page ─────────────────────────────────────────────────────────────────────

export default async function HomePage({ searchParams }: Props) {
  const { date: dateParam } = await searchParams;
  const today = todayStr();
  const date = dateParam ?? today;
  const isToday = date === today;

  const matches = await fetchMatches({ date, limit: 100 });
  const groups = groupMatches(matches);
  const totalLive = liveCount(matches);

  // When empty: find the most recent date with data to offer a jump link.
  let lastDate: string | null = null;
  if (groups.length === 0) {
    const recent = await fetchMatches({ order: "desc", limit: 1 });
    if (recent.length > 0) {
      lastDate = recent[0].scheduled_at.slice(0, 10);
    }
  }

  const prevDate = addDays(date, -1);
  const nextDate = addDays(date, 1);
  const isFuture = date > today;

  return (
    <main className="max-w-6xl mx-auto px-4 py-6">

      {/* ── Date navigation ───────────────────────────────────── */}
      <div className="flex items-center justify-between mb-6">
        <Link
          href={`/?date=${prevDate}`}
          className="flex items-center gap-1.5 text-frost/40 hover:text-frost text-sm px-3 py-2 rounded-lg hover:bg-white/5 transition-colors"
        >
          ← <span className="hidden sm:inline capitalize">{formatDateShort(prevDate)}</span>
        </Link>

        <div className="flex flex-col items-center gap-1">
          <span className="text-frost text-sm font-medium capitalize">
            {formatDateLabel(date)}
          </span>
          {!isToday && (
            <Link href="/" className="text-signal text-xs hover:underline">
              Hoje →
            </Link>
          )}
        </div>

        <Link
          href={`/?date=${nextDate}`}
          className={`flex items-center gap-1.5 text-sm px-3 py-2 rounded-lg transition-colors ${
            isFuture
              ? "text-frost/20 pointer-events-none"
              : "text-frost/40 hover:text-frost hover:bg-white/5"
          }`}
        >
          <span className="hidden sm:inline capitalize">{formatDateShort(nextDate)}</span> →
        </Link>
      </div>

      {/* ── Two-column layout ─────────────────────────────────── */}
      <div className="lg:grid lg:grid-cols-[220px_1fr] lg:gap-8 lg:items-start">

        {/* Sidebar */}
        {groups.length > 0 && (
          <aside className="hidden lg:block sticky top-6">
            <p className="text-frost/40 text-[11px] font-semibold tracking-widest uppercase mb-3 px-2.5">
              {totalLive > 0 ? `● ${totalLive} ao vivo` : "Competições"}
            </p>
            <nav className="space-y-0.5">
              {groups.map(g => {
                const live = liveCount(g.matches);
                const flag = countryFlag(g.competition.country_code);
                const compHref = `/competitions/${g.competition.slug}/${g.season}`;
                return (
                  <Link
                    key={g.competition.id}
                    href={compHref}
                    className="flex items-center justify-between px-2.5 py-2 rounded-lg hover:bg-white/5 transition-colors group"
                  >
                    <div className="flex items-center gap-2 min-w-0">
                      {flag ? (
                        <span className="text-xs leading-none shrink-0">{flag}</span>
                      ) : (
                        <span className="w-3 h-3 rounded-full bg-white/10 shrink-0" />
                      )}
                      <span className="text-frost/60 text-sm truncate group-hover:text-frost transition-colors">
                        {g.competition.name}
                      </span>
                    </div>
                    {live > 0 && (
                      <span className="w-1.5 h-1.5 rounded-full bg-signal animate-live-pulse shrink-0 ml-2" />
                    )}
                  </Link>
                );
              })}
            </nav>
          </aside>
        )}

        {/* Main feed */}
        <div className={groups.length === 0 ? "lg:col-span-2" : ""}>
          {groups.length === 0 ? (
            <div className="py-16 flex flex-col items-center gap-4 text-center">
              <p className="text-frost/40 text-sm">
                Sem partidas em {formatDateLabel(date)}.
              </p>
              {lastDate && lastDate !== date && (
                <Link
                  href={`/?date=${lastDate}`}
                  className="text-signal hover:underline text-sm"
                >
                  Ver último dia com partidas ({formatDateShort(lastDate)}) →
                </Link>
              )}
            </div>
          ) : (
            <div className="space-y-8">
              {groups.map(g => {
                const live = liveCount(g.matches);
                const flag = countryFlag(g.competition.country_code);
                const compHref = `/competitions/${g.competition.slug}/${g.season}`;
                return (
                  <section key={g.competition.id}>
                    {/* Competition header */}
                    <div className="flex items-center justify-between mb-3 px-0.5">
                      <Link href={compHref} className="flex items-center gap-2.5 group/comp">
                        {flag && (
                          <span className="text-base leading-none">{flag}</span>
                        )}
                        <span className="text-frost/70 group-hover/comp:text-frost text-xs font-semibold tracking-widest uppercase transition-colors">
                          {g.competition.name}
                        </span>
                        {live > 0 && (
                          <span className="flex items-center gap-1.5 text-signal text-xs">
                            <span className="w-1.5 h-1.5 rounded-full bg-signal animate-live-pulse inline-block" />
                            {live} ao vivo
                          </span>
                        )}
                      </Link>
                      <Link
                        href={compHref}
                        className="text-frost/30 hover:text-signal text-xs transition-colors shrink-0 ml-4"
                      >
                        Ver →
                      </Link>
                    </div>

                    {/* Match cards — panel with dividers */}
                    <div className="bg-ink rounded-xl overflow-hidden divide-y divide-white/5">
                      {g.matches.map(m => (
                        <MatchCard key={m.id} match={m} plain />
                      ))}
                    </div>
                  </section>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </main>
  );
}
