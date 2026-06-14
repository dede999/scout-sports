-- Seed: Copa do Mundo FIFA 2026
-- Uso: psql $DATABASE_URL -f db/seeds/world_cup_2026.sql
--
-- Formato 2026: 48 seleções, 12 grupos de 4 (A–L).
--   Top 2 de cada grupo + 8 melhores 3ºs = 32 seleções avançam.
--
-- Após rodar este seed, importe as partidas com:
--   apifootball --leagues=1 --mode=historical --season=2026
--   apifootball --leagues=1 --mode=standings  --season=2026

-- ─── IDs fixos (UUIDs v4 válidos) ─────────────────────────────────────────────
-- competition : f0262026-0000-4000-8000-000000000001
-- stage       : f0262026-0000-4000-8000-000000000002

-- ─── Competition ──────────────────────────────────────────────────────────────

INSERT INTO competitions (
    id, sport_id, name, slug, season, tier, country_code, structure_config
) VALUES (
    'f0262026-0000-4000-8000-000000000001',
    'a0000000-0000-0000-0000-000000000001',
    'Copa do Mundo FIFA', 'copa-do-mundo', 2026, 0,
    NULL,
    '{
        "has_groups": true,
        "num_groups": 12,
        "group_labels": ["A","B","C","D","E","F","G","H","I","J","K","L"],
        "teams_per_group": 4,
        "advance_top": 2,
        "advance_best_third": 8,
        "matches_expected": 104,
        "host_countries": ["USA","CAN","MEX"],
        "tiebreaker_order": ["points","gd","gf","h2h","fairplay"]
    }'::jsonb
) ON CONFLICT (slug, season) DO NOTHING;

-- ─── Stage: Fase de Grupos ────────────────────────────────────────────────────

INSERT INTO competition_stages (
    id, competition_id, name, slug, stage_type, "order",
    starts_at, ends_at, status
) VALUES (
    'f0262026-0000-4000-8000-000000000002',
    'f0262026-0000-4000-8000-000000000001',
    'Copa do Mundo FIFA 2026 — Fase de Grupos',
    'main', 'league', 1,
    '2026-06-11 00:00:00+00',
    '2026-07-03 00:00:00+00',
    'upcoming'
) ON CONFLICT (competition_id, slug) DO NOTHING;

-- ─── Standing zones (scope='group', aplicadas por rank_in_group) ──────────────

INSERT INTO standing_zones (stage_id, name, rank_from, rank_to, scope, color)
SELECT 'f0262026-0000-4000-8000-000000000002', 'Classificados', 1, 2, 'group', '#00C896'
WHERE NOT EXISTS (
    SELECT 1 FROM standing_zones
    WHERE stage_id = 'f0262026-0000-4000-8000-000000000002' AND name = 'Classificados'
);

INSERT INTO standing_zones (stage_id, name, rank_from, rank_to, scope, color)
SELECT 'f0262026-0000-4000-8000-000000000002', 'Possível Classificação', 3, 3, 'group', '#FACC15'
WHERE NOT EXISTS (
    SELECT 1 FROM standing_zones
    WHERE stage_id = 'f0262026-0000-4000-8000-000000000002' AND name = 'Possível Classificação'
);

INSERT INTO standing_zones (stage_id, name, rank_from, rank_to, scope, color)
SELECT 'f0262026-0000-4000-8000-000000000002', 'Eliminados', 4, 4, 'group', '#FF4D4D'
WHERE NOT EXISTS (
    SELECT 1 FROM standing_zones
    WHERE stage_id = 'f0262026-0000-4000-8000-000000000002' AND name = 'Eliminados'
);
