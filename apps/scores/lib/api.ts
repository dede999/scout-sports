import type { Match, Standing, TeamHistory, CompetitionMeta, CompetitionSeason, TopScorer, TopCard, KnockoutRound } from "@scout/shared/types";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

type MatchesParams = {
  status?: string;
  today?: boolean;
  date?: string;
  from_date?: string;
  competition_id?: string;
  limit?: number;
  order?: "asc" | "desc";
};

async function get<T>(path: string, init?: RequestInit): Promise<T | null> {
  try {
    const res = await fetch(`${API}${path}`, init);
    if (!res.ok) return null;
    const { data } = await res.json();
    return data as T;
  } catch {
    return null;
  }
}

export async function fetchMatches(params: MatchesParams = {}): Promise<Match[]> {
  const qs = new URLSearchParams();
  if (params.status)         qs.set("status", params.status);
  if (params.today)          qs.set("today", "1");
  if (params.date)           qs.set("date", params.date);
  if (params.from_date)      qs.set("from_date", params.from_date);
  if (params.competition_id) qs.set("competition_id", params.competition_id);
  if (params.limit)          qs.set("limit", String(params.limit));
  if (params.order)          qs.set("order", params.order);

  const query = qs.toString() ? `?${qs}` : "";
  return (await get<Match[]>(`/v1/matches${query}`, { next: { revalidate: 30 } })) ?? [];
}

export async function fetchMatch(id: string): Promise<Match | null> {
  return get<Match>(`/v1/matches/${id}`, { next: { revalidate: 10 } });
}

export async function fetchStandings(stageId: string): Promise<Standing[]> {
  return (await get<Standing[]>(`/v1/standings/${stageId}`, { next: { revalidate: 60 } })) ?? [];
}

export async function fetchTeamHistory(teamId: string): Promise<TeamHistory | null> {
  return get<TeamHistory>(`/v1/teams/${teamId}`, { next: { revalidate: 3600 } });
}

export async function fetchCompetitionSeason(slug: string, season: number): Promise<CompetitionSeason | null> {
  return get<CompetitionSeason>(`/v1/competitions/${slug}/season/${season}`, { cache: "no-store" });
}

export async function fetchTopScorers(slug: string, season: number, limit = 20): Promise<TopScorer[]> {
  const qs = new URLSearchParams({ season: String(season), limit: String(limit) });
  return (await get<TopScorer[]>(`/v1/competitions/${slug}/scorers?${qs}`, { next: { revalidate: 3600 } })) ?? [];
}

export async function fetchTopCards(slug: string, season: number, limit = 10): Promise<TopCard[]> {
  const qs = new URLSearchParams({ season: String(season), limit: String(limit) });
  return (await get<TopCard[]>(`/v1/competitions/${slug}/cards?${qs}`, { next: { revalidate: 3600 } })) ?? [];
}

export async function fetchCompetitions(): Promise<CompetitionMeta[]> {
  const cache = process.env.NODE_ENV === "development"
    ? { cache: "no-store" as const }
    : { next: { revalidate: 3600 } };
  return (await get<CompetitionMeta[]>("/v1/competitions", cache)) ?? [];
}

export async function fetchRounds(slug: string, season: number): Promise<KnockoutRound[]> {
  const qs = new URLSearchParams({ season: String(season) });
  return (await get<KnockoutRound[]>(`/v1/competitions/${slug}/rounds?${qs}`, { next: { revalidate: 60 } })) ?? [];
}
