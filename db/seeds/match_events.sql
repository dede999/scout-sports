-- ─── Match events + stats for the demo live matches ──────────────────────────

-- Update live Flamengo 2-1 Palmeiras (67') with realistic stats
UPDATE matches
SET stats = '{
  "possession":       {"home": 52, "away": 48},
  "shots":            {"home": 11, "away": 8},
  "shots_on_target":  {"home": 5,  "away": 3},
  "corners":          {"home": 4,  "away": 3},
  "fouls":            {"home": 9,  "away": 12},
  "yellow_cards":     {"home": 1,  "away": 1},
  "offsides":         {"home": 2,  "away": 1},
  "saves":            {"home": 2,  "away": 3}
}'::jsonb
WHERE id = 'a1000001-0000-0000-0000-000000000001';

-- ─── Events for Flamengo 2-1 Palmeiras ────────────────────────────────────────
-- Flamengo = d0000001-...001  Palmeiras = d0000001-...002
INSERT INTO match_events (id, match_id, team_id, type, clock_snapshot, payload) VALUES

    -- 23' — Gol Flamengo (Gerson)
    ('aaaa0001-0000-0000-0000-000000000001',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000001',
     'goal',
     '{"elapsed":23,"period":1}',
     '{"player_name":"Gerson","assist":"De Arrascaeta"}'),

    -- 35' — Cartão amarelo Palmeiras (Zé Rafael)
    ('aaaa0001-0000-0000-0000-000000000002',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000002',
     'yellow',
     '{"elapsed":35,"period":1}',
     '{"player_name":"Zé Rafael","reason":"foul"}'),

    -- 45' — Intervalo
    ('aaaa0001-0000-0000-0000-000000000003',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000001',
     'half_time',
     '{"elapsed":45,"period":1}',
     '{}'),

    -- 52' — Gol Palmeiras (Estêvão)
    ('aaaa0001-0000-0000-0000-000000000004',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000002',
     'goal',
     '{"elapsed":52,"period":2}',
     '{"player_name":"Estêvão","assist":"Raphael Veiga"}'),

    -- 61' — Cartão amarelo Flamengo (Léo Pereira)
    ('aaaa0001-0000-0000-0000-000000000005',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000001',
     'yellow',
     '{"elapsed":61,"period":2}',
     '{"player_name":"Léo Pereira","reason":"foul"}'),

    -- 64' — Gol Flamengo (Pedro)
    ('aaaa0001-0000-0000-0000-000000000006',
     'a1000001-0000-0000-0000-000000000001',
     'd0000001-0000-0000-0000-000000000001',
     'goal',
     '{"elapsed":64,"period":2}',
     '{"player_name":"Pedro","assist":"Everton Cebolinha"}')

ON CONFLICT (id) DO NOTHING;

-- ─── Events for São Paulo 0-0 Corinthians (intervalo) ─────────────────────────
-- São Paulo = d0000001-...006  Corinthians = d0000001-...007
INSERT INTO match_events (id, match_id, team_id, type, clock_snapshot, payload) VALUES

    -- 18' — Cartão amarelo Corinthians
    ('aaaa0002-0000-0000-0000-000000000001',
     'a1000001-0000-0000-0000-000000000002',
     'd0000001-0000-0000-0000-000000000007',
     'yellow',
     '{"elapsed":18,"period":1}',
     '{"player_name":"Fausto Vera","reason":"tackle"}'),

    -- 45' — Intervalo
    ('aaaa0002-0000-0000-0000-000000000002',
     'a1000001-0000-0000-0000-000000000002',
     'd0000001-0000-0000-0000-000000000006',
     'half_time',
     '{"elapsed":45,"period":1}',
     '{}')

ON CONFLICT (id) DO NOTHING;

-- Update São Paulo 0-0 Corinthians with stats
UPDATE matches
SET stats = '{
  "possession":       {"home": 55, "away": 45},
  "shots":            {"home": 4,  "away": 3},
  "shots_on_target":  {"home": 1,  "away": 1},
  "corners":          {"home": 2,  "away": 1},
  "fouls":            {"home": 7,  "away": 10},
  "yellow_cards":     {"home": 0,  "away": 1},
  "offsides":         {"home": 1,  "away": 0},
  "saves":            {"home": 1,  "away": 0}
}'::jsonb
WHERE id = 'a1000001-0000-0000-0000-000000000002';
