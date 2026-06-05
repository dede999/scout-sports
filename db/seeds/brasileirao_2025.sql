-- Seed: Brasileirão Série A 2025
-- Uso: psql $DATABASE_URL -f db/seeds/brasileirao_2025.sql

INSERT INTO sports (id, slug, name, config) VALUES (
    'a0000000-0000-0000-0000-000000000001', 'football', 'Futebol',
    '{"positions":["GK","CB","LB","RB","DM","CM","AM","LW","RW","ST"],"periods":2,"period_duration_minutes":45}'
) ON CONFLICT (slug) DO NOTHING;

INSERT INTO sport_stat_schemas (sport_id, basic_stats_schema, advanced_stats_schema, celebration_events)
VALUES (
    'a0000000-0000-0000-0000-000000000001',
    '{"mp":"matches played","w":"wins","d":"draws","l":"losses","gf":"goals for","ga":"goals against","gd":"goal difference","pts":"points"}',
    '{"xg":"expected goals","xga":"expected goals against","ppda":"passes per defensive action","possession":"possession %"}',
    '{
      "goal":        {"intensity":"max",    "labels":{"pt-BR":"GOL!",         "en-US":"GOAL!",      "es":"¡GOL!"}},
      "own_goal":    {"intensity":"max",    "labels":{"pt-BR":"GOL CONTRA!",  "en-US":"OWN GOAL!",  "es":"¡AUTOGOL!"}},
      "penalty_goal":{"intensity":"max",    "labels":{"pt-BR":"PÊNALTI!",     "en-US":"PENALTY!",   "es":"¡PENAL!"}},
      "red":         {"intensity":"medium", "labels":{"pt-BR":"EXPULSO",      "en-US":"RED CARD",   "es":"EXPULSADO"}}
    }'
) ON CONFLICT (sport_id) DO NOTHING;

INSERT INTO competitions (id, sport_id, name, slug, season, tier, country_code, structure_config) VALUES (
    'b0000000-0000-0000-0000-000000000001',
    'a0000000-0000-0000-0000-000000000001',
    'Brasileirão Série A', 'brasileirao-serie-a', 2025, 1, 'BRA',
    '{"has_conferences":false,"has_divisions":false,"tiebreaker_order":["points","wins","gd","gf","h2h","fairplay"]}'
) ON CONFLICT (slug, season) DO NOTHING;

INSERT INTO competition_stages (id, competition_id, name, slug, stage_type, "order", points_config, standings_rule, starts_at, ends_at, status)
VALUES (
    'c0000000-0000-0000-0000-000000000001',
    'b0000000-0000-0000-0000-000000000001',
    'Temporada Regular', 'regular-season', 'league', 1,
    '{"win":3,"draw":1,"loss":0}',
    '{"tiebreaker_order":["points","wins","gd","gf","h2h","fairplay"]}',
    '2025-03-29', '2025-12-07', 'active'
) ON CONFLICT DO NOTHING;

INSERT INTO teams (id, sport_id, name, abbr, colors, crest_url, external_ids) VALUES
    ('d0000001-0000-0000-0000-000000000001','a0000000-0000-0000-0000-000000000001','Flamengo',    'FLA','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000002','a0000000-0000-0000-0000-000000000001','Palmeiras',   'PAL','{"primary":"#006437","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000003','a0000000-0000-0000-0000-000000000001','Atlético-MG', 'CAM','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000004','a0000000-0000-0000-0000-000000000001','Botafogo',    'BOT','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000005','a0000000-0000-0000-0000-000000000001','Fluminense',  'FLU','{"primary":"#9B1F2E","secondary":"#3D5A35"}','','{}'),
    ('d0000001-0000-0000-0000-000000000006','a0000000-0000-0000-0000-000000000001','São Paulo',   'SAO','{"primary":"#E2231A","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000007','a0000000-0000-0000-0000-000000000001','Corinthians', 'COR','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000008','a0000000-0000-0000-0000-000000000001','Internacional','INT','{"primary":"#CC0000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000009','a0000000-0000-0000-0000-000000000001','Grêmio',      'GRE','{"primary":"#0C3E8B","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000010','a0000000-0000-0000-0000-000000000001','Vasco',       'VAS','{"primary":"#000000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000011','a0000000-0000-0000-0000-000000000001','Cruzeiro',    'CRU','{"primary":"#0D3692","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000012','a0000000-0000-0000-0000-000000000001','Bahia',       'BAH','{"primary":"#0038A8","secondary":"#E4002B"}','','{}'),
    ('d0000001-0000-0000-0000-000000000013','a0000000-0000-0000-0000-000000000001','Fortaleza',   'FOR','{"primary":"#0A2966","secondary":"#CC0000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000014','a0000000-0000-0000-0000-000000000001','Athletico-PR','CAP','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000015','a0000000-0000-0000-0000-000000000001','Bragantino',  'RBB','{"primary":"#E60000","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000016','a0000000-0000-0000-0000-000000000001','Criciúma',    'CRI','{"primary":"#F5C400","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000017','a0000000-0000-0000-0000-000000000001','Juventude',   'JUV','{"primary":"#007A33","secondary":"#FFFFFF"}','','{}'),
    ('d0000001-0000-0000-0000-000000000018','a0000000-0000-0000-0000-000000000001','Vitória',     'VIT','{"primary":"#CC0000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000019','a0000000-0000-0000-0000-000000000001','Atlético-GO', 'ACG','{"primary":"#E60000","secondary":"#000000"}','','{}'),
    ('d0000001-0000-0000-0000-000000000020','a0000000-0000-0000-0000-000000000001','Cuiabá',      'CUI','{"primary":"#FFD700","secondary":"#008000"}','','{}')
ON CONFLICT DO NOTHING;
