const EUROPEAN_CALENDARS = new Set([
  "GBR", "ITA", "ESP", "DEU", "FRA", "NLD", "BEL", "PRT",
  "SCO", "TUR", "GRC", "RUS", "UKR", "NOR", "SWE", "DEN",
]);

export function formatSeasonLabel(season: number, countryCode?: string): string {
  if (countryCode && EUROPEAN_CALENDARS.has(countryCode.trim().toUpperCase())) {
    return `${season}-${String(season + 1).slice(-2)}`;
  }
  return String(season);
}
