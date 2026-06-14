export type MatchStatus = "scheduled"|"live"|"halftime"|"finished"|"postponed"|"cancelled";
export type MatchEventType =
  | "goal"|"own_goal"|"yellow"|"red"|"sub"|"penalty_goal"|"full_time"|"half_time"
  | "homerun"|"grand_slam"|"run_scored"|"strikeout"|"inning_end"
  | "hat_trick"|"penalty_shot_goal"|"period_end"
  | "six"|"four"|"wicket"|"run";

export type CelebrationIntensity = "max"|"high"|"medium";
export type SubscriptionTier = "free"|"pro";

export interface TeamColors { primary: string; secondary: string; }

export interface Team {
  id: string; sport_id: string; name: string; abbr: string;
  colors: TeamColors; crest_url: string; arena?: string;
}

export interface Athlete {
  id: string; sport_id: string; current_team_id?: string;
  name: string; position: string; photo_url?: string;
}

export interface CompetitionMeta {
  id: string; name: string; slug: string;
  country_code?: string; tier: number;
  latest_season?: number;
}

export interface Match {
  id: string; sport_id: string; competition_id: string; stage_id: string;
  home_team_id: string; away_team_id: string; scheduled_at: string;
  status: MatchStatus; score: Record<string,unknown>; clock: Record<string,unknown>;
  stats?: Record<string,unknown>; series_id?: string; round?: string;
  home_team?: Team; away_team?: Team; events?: MatchEvent[];
  competition?: CompetitionMeta;
}

export interface MatchEvent {
  id: string; match_id: string; athlete_id?: string; team_id: string;
  type: MatchEventType; clock_snapshot: Record<string,unknown>;
  payload?: Record<string,unknown>; created_at: string;
  team?: Team; athlete?: Athlete;
}

export interface Standing {
  id: string; stage_id: string; team_id: string;
  rank_overall?: number; rank_in_group?: number;
  group_name?: string; seed?: number;
  played: number; wins: number; draws: number; losses: number;
  goals_for: number; goals_against: number; goal_diff: number; points: number;
  form: string[]; clinched: boolean;
  zone_id?: string; zone_color?: string; zone_name?: string;
  wc_rank?: number; bracket_partition?: string;
  extra_stats?: Record<string,unknown>; team?: Team;
}

export interface SeasonCompetition {
  competition_id: string;
  competition_name: string;
  competition_slug: string;
  finish?: string;
  final_rank?: number;
  is_league: boolean;
  basic_stats: {
    played?: number; wins?: number; draws?: number; losses?: number;
    goals_for?: number; goals_against?: number; points?: number;
  };
}

export interface TeamSeasonGroup {
  season: number;
  entries: SeasonCompetition[];
}

export interface TeamHistory {
  team: Team;
  sport_name: string;
  history: TeamSeasonGroup[];
}

export interface CelebrationEvent {
  intensity: CelebrationIntensity;
  labels: Record<string, string>;
}

export interface User {
  id: string; email: string;
  subscription_tier: SubscriptionTier;
  ads_enabled: boolean; country_code: string;
}

export interface FantasyTeam {
  id: string; league_id: string; user_id: string;
  name: string; colors: TeamColors; crest_preset: string;
  waiver_priority: number; faab_budget: number; season: number;
}

export interface CompetitionSeason {
  id: string; name: string; slug: string;
  country_code?: string; tier: number;
  stage_id: string; season: number;
  seasons: number[];
  matches_with_score: number;
  matches_with_events: number;
  matches_expected: number;
}

export interface TopScorer {
  athlete_id: string; athlete_name: string;
  team_id?: string; team_name?: string; team_colors?: TeamColors;
  goals: number; assists: number; own_goals: number; penalty_goals: number;
}

export interface TopCard {
  athlete_id: string; athlete_name: string;
  team_id?: string; team_name?: string; team_colors?: TeamColors;
  yellow_cards: number; red_cards: number;
}

export interface KnockoutSeries {
  home_team_id: string; away_team_id: string;
  home_team?: Team; away_team?: Team;
  legs: Match[];
}

export interface KnockoutRound {
  label: string; order: number;
  series: KnockoutSeries[];
}
