import type { Match, Standing } from "@scout/shared/types";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

type MatchesParams = {
  status?: string;
  today?: boolean;
  date?: string;
  competition_id?: string;
  limit?: number;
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
  if (params.status)        qs.set("status", params.status);
  if (params.today)         qs.set("today", "1");
  if (params.date)          qs.set("date", params.date);
  if (params.competition_id) qs.set("competition_id", params.competition_id);
  if (params.limit)         qs.set("limit", String(params.limit));

  const query = qs.toString() ? `?${qs}` : "";
  return (await get<Match[]>(`/v1/matches${query}`, { next: { revalidate: 30 } })) ?? [];
}

export async function fetchMatch(id: string): Promise<Match | null> {
  return get<Match>(`/v1/matches/${id}`, { next: { revalidate: 10 } });
}

export async function fetchStandings(stageId: string): Promise<Standing[]> {
  return (await get<Standing[]>(`/v1/standings/${stageId}`, { next: { revalidate: 60 } })) ?? [];
}
