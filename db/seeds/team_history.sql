-- ─── Team history seed ────────────────────────────────────────────────────────
-- Competitions for 2022, 2023, 2024 (Brasileirão + continental/domestic cups)
-- team_season_stats for 5 main teams across 3 seasons

-- ─── Competitions ─────────────────────────────────────────────────────────────
INSERT INTO competitions (id, sport_id, name, slug, season, tier, country_code, structure_config) VALUES
    -- 2024
    ('b0000000-0000-0000-0000-000000002401','a0000000-0000-0000-0000-000000000001',
     'Brasileirão Série A','brasileirao-serie-a',2024,1,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002402','a0000000-0000-0000-0000-000000000001',
     'Copa Libertadores','copa-libertadores',2024,1,NULL,'{}'),
    ('b0000000-0000-0000-0000-000000002403','a0000000-0000-0000-0000-000000000001',
     'Copa do Brasil','copa-do-brasil',2024,2,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002404','a0000000-0000-0000-0000-000000000001',
     'Copa Sul-Americana','copa-sul-americana',2024,2,NULL,'{}'),
    -- 2023
    ('b0000000-0000-0000-0000-000000002301','a0000000-0000-0000-0000-000000000001',
     'Brasileirão Série A','brasileirao-serie-a',2023,1,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002302','a0000000-0000-0000-0000-000000000001',
     'Copa Libertadores','copa-libertadores',2023,1,NULL,'{}'),
    ('b0000000-0000-0000-0000-000000002303','a0000000-0000-0000-0000-000000000001',
     'Copa do Brasil','copa-do-brasil',2023,2,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002304','a0000000-0000-0000-0000-000000000001',
     'Copa Sul-Americana','copa-sul-americana',2023,2,NULL,'{}'),
    -- 2022
    ('b0000000-0000-0000-0000-000000002201','a0000000-0000-0000-0000-000000000001',
     'Brasileirão Série A','brasileirao-serie-a',2022,1,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002202','a0000000-0000-0000-0000-000000000001',
     'Copa Libertadores','copa-libertadores',2022,1,NULL,'{}'),
    ('b0000000-0000-0000-0000-000000002203','a0000000-0000-0000-0000-000000000001',
     'Copa do Brasil','copa-do-brasil',2022,2,'BRA','{}'),
    ('b0000000-0000-0000-0000-000000002204','a0000000-0000-0000-0000-000000000001',
     'Copa Sul-Americana','copa-sul-americana',2022,2,NULL,'{}')
ON CONFLICT (slug, season) DO NOTHING;

-- ─── team_season_stats ────────────────────────────────────────────────────────
-- Flamengo  = d0000001-...001
-- Palmeiras = d0000001-...002
-- Atlético-MG = d0000001-...003
-- Botafogo  = d0000001-...004
-- Internacional = d0000001-...008

INSERT INTO team_season_stats
    (id, team_id, competition_id, season, finish, final_rank, basic_stats)
VALUES

-- ════ 2024 ════════════════════════════════════════════════════════════════════

-- Botafogo — Campeão Brasileiro + eliminado na fase de grupos da Libertadores
('90000001-2400-0000-0000-000000000001',
 'd0000001-0000-0000-0000-000000000004',
 'b0000000-0000-0000-0000-000000002401',
 2024,'Campeão',1,
 '{"played":38,"wins":22,"draws":10,"losses":6,"goals_for":54,"goals_against":24,"points":76}'),

('90000001-2400-0000-0000-000000000002',
 'd0000001-0000-0000-0000-000000000004',
 'b0000000-0000-0000-0000-000000002402',
 2024,'Fase de Grupos',NULL,
 '{"played":6,"wins":2,"draws":1,"losses":3,"goals_for":8,"goals_against":9,"points":7}'),

-- Palmeiras — 3º no Brasileiro + semifinal Libertadores + final Copa do Brasil
('90000001-2400-0000-0000-000000000003',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002401',
 2024,'3º lugar',3,
 '{"played":38,"wins":18,"draws":10,"losses":10,"goals_for":52,"goals_against":38,"points":64}'),

('90000001-2400-0000-0000-000000000004',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002402',
 2024,'Semifinal',NULL,
 '{"played":12,"wins":7,"draws":2,"losses":3,"goals_for":21,"goals_against":14,"points":23}'),

('90000001-2400-0000-0000-000000000005',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002403',
 2024,'Vice-campeão',NULL,
 '{"played":12,"wins":7,"draws":1,"losses":4,"goals_for":19,"goals_against":13,"points":22}'),

-- Flamengo — 4º no Brasileiro + quartas Libertadores + quartas Copa do Brasil
('90000001-2400-0000-0000-000000000006',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002401',
 2024,'4º lugar',4,
 '{"played":38,"wins":17,"draws":11,"losses":10,"goals_for":59,"goals_against":41,"points":62}'),

('90000001-2400-0000-0000-000000000007',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002402',
 2024,'Quartas de Final',NULL,
 '{"played":10,"wins":5,"draws":3,"losses":2,"goals_for":17,"goals_against":10,"points":18}'),

('90000001-2400-0000-0000-000000000008',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002403',
 2024,'Quartas de Final',NULL,
 '{"played":8,"wins":4,"draws":2,"losses":2,"goals_for":12,"goals_against":9,"points":14}'),

-- Atlético-MG — 5º Brasileiro + Campeão Libertadores + Campeão Copa do Brasil (dupla coroa)
('90000001-2400-0000-0000-000000000009',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002401',
 2024,'5º lugar',5,
 '{"played":38,"wins":16,"draws":9,"losses":13,"goals_for":55,"goals_against":47,"points":57}'),

('90000001-2400-0000-0000-000000000010',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002402',
 2024,'Campeão',1,
 '{"played":14,"wins":9,"draws":3,"losses":2,"goals_for":28,"goals_against":13,"points":30}'),

('90000001-2400-0000-0000-000000000011',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002403',
 2024,'Campeão',1,
 '{"played":14,"wins":8,"draws":4,"losses":2,"goals_for":24,"goals_against":12,"points":28}'),

-- Internacional — 8º Brasileiro + Sul-Americana (eliminado nas oitavas)
('90000001-2400-0000-0000-000000000012',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002401',
 2024,'8º lugar',8,
 '{"played":38,"wins":13,"draws":12,"losses":13,"goals_for":46,"goals_against":48,"points":51}'),

('90000001-2400-0000-0000-000000000013',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002404',
 2024,'Oitavas de Final',NULL,
 '{"played":8,"wins":3,"draws":2,"losses":3,"goals_for":10,"goals_against":11,"points":11}'),

-- ════ 2023 ════════════════════════════════════════════════════════════════════

-- Botafogo — 2º Brasileiro 2023 (famoso colapso na reta final, perdeu o título para o Palmeiras)
('90000001-2300-0000-0000-000000000001',
 'd0000001-0000-0000-0000-000000000004',
 'b0000000-0000-0000-0000-000000002301',
 2023,'2º lugar',2,
 '{"played":38,"wins":20,"draws":7,"losses":11,"goals_for":57,"goals_against":42,"points":67}'),

('90000001-2300-0000-0000-000000000002',
 'd0000001-0000-0000-0000-000000000004',
 'b0000000-0000-0000-0000-000000002302',
 2023,'Oitavas de Final',NULL,
 '{"played":8,"wins":4,"draws":1,"losses":3,"goals_for":12,"goals_against":10,"points":13}'),

-- Palmeiras — Campeão Brasileiro 2023
('90000001-2300-0000-0000-000000000003',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002301',
 2023,'Campeão',1,
 '{"played":38,"wins":22,"draws":7,"losses":9,"goals_for":70,"goals_against":36,"points":73}'),

('90000001-2300-0000-0000-000000000004',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002302',
 2023,'Quartas de Final',NULL,
 '{"played":10,"wins":6,"draws":2,"losses":2,"goals_for":18,"goals_against":9,"points":20}'),

('90000001-2300-0000-0000-000000000005',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002303',
 2023,'Final',NULL,
 '{"played":12,"wins":7,"draws":2,"losses":3,"goals_for":20,"goals_against":13,"points":23}'),

-- Flamengo — 7º Brasileiro 2023 + Semifinal Libertadores
('90000001-2300-0000-0000-000000000006',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002301',
 2023,'7º lugar',7,
 '{"played":38,"wins":14,"draws":10,"losses":14,"goals_for":51,"goals_against":50,"points":52}'),

('90000001-2300-0000-0000-000000000007',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002302',
 2023,'Semifinal',NULL,
 '{"played":12,"wins":7,"draws":2,"losses":3,"goals_for":21,"goals_against":12,"points":23}'),

('90000001-2300-0000-0000-000000000008',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002303',
 2023,'Oitavas de Final',NULL,
 '{"played":6,"wins":3,"draws":1,"losses":2,"goals_for":9,"goals_against":8,"points":10}'),

-- Atlético-MG — 4º Brasileiro 2023
('90000001-2300-0000-0000-000000000009',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002301',
 2023,'4º lugar',4,
 '{"played":38,"wins":18,"draws":6,"losses":14,"goals_for":57,"goals_against":49,"points":60}'),

('90000001-2300-0000-0000-000000000010',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002302',
 2023,'Quartas de Final',NULL,
 '{"played":10,"wins":5,"draws":3,"losses":2,"goals_for":16,"goals_against":11,"points":18}'),

('90000001-2300-0000-0000-000000000011',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002304',
 2023,'Semifinal',NULL,
 '{"played":10,"wins":5,"draws":2,"losses":3,"goals_for":14,"goals_against":12,"points":17}'),

-- Internacional — 11º Brasileiro 2023 + Libertadores fase de grupos
('90000001-2300-0000-0000-000000000012',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002301',
 2023,'11º lugar',11,
 '{"played":38,"wins":14,"draws":9,"losses":15,"goals_for":48,"goals_against":52,"points":51}'),

('90000001-2300-0000-0000-000000000013',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002302',
 2023,'Fase de Grupos',NULL,
 '{"played":6,"wins":1,"draws":2,"losses":3,"goals_for":6,"goals_against":9,"points":5}'),

-- ════ 2022 ════════════════════════════════════════════════════════════════════

-- Palmeiras — Campeão Brasileiro 2022 + Campeão Libertadores 2022 (bi-campeão)
('90000001-2200-0000-0000-000000000001',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002201',
 2022,'Campeão',1,
 '{"played":38,"wins":21,"draws":11,"losses":6,"goals_for":62,"goals_against":32,"points":74}'),

('90000001-2200-0000-0000-000000000002',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002202',
 2022,'Campeão',1,
 '{"played":14,"wins":10,"draws":2,"losses":2,"goals_for":29,"goals_against":12,"points":32}'),

('90000001-2200-0000-0000-000000000003',
 'd0000001-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000002203',
 2022,'Oitavas de Final',NULL,
 '{"played":4,"wins":2,"draws":0,"losses":2,"goals_for":5,"goals_against":6,"points":6}'),

-- Flamengo — 5º Brasileiro 2022 + Campeão Copa do Brasil 2022 + Finalista Libertadores 2022
('90000001-2200-0000-0000-000000000004',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002201',
 2022,'5º lugar',5,
 '{"played":38,"wins":17,"draws":7,"losses":14,"goals_for":68,"goals_against":56,"points":58}'),

('90000001-2200-0000-0000-000000000005',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002202',
 2022,'Vice-campeão',NULL,
 '{"played":14,"wins":8,"draws":3,"losses":3,"goals_for":26,"goals_against":15,"points":27}'),

('90000001-2200-0000-0000-000000000006',
 'd0000001-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000002203',
 2022,'Campeão',1,
 '{"played":12,"wins":8,"draws":2,"losses":2,"goals_for":22,"goals_against":10,"points":26}'),

-- Atlético-MG — 2º Brasileiro 2022 + Quartas Libertadores
('90000001-2200-0000-0000-000000000007',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002201',
 2022,'2º lugar',2,
 '{"played":38,"wins":20,"draws":9,"losses":9,"goals_for":58,"goals_against":37,"points":69}'),

('90000001-2200-0000-0000-000000000008',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002202',
 2022,'Quartas de Final',NULL,
 '{"played":10,"wins":6,"draws":1,"losses":3,"goals_for":18,"goals_against":13,"points":19}'),

('90000001-2200-0000-0000-000000000009',
 'd0000001-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000002203',
 2022,'Semifinal',NULL,
 '{"played":8,"wins":4,"draws":2,"losses":2,"goals_for":13,"goals_against":9,"points":14}'),

-- Botafogo — 11º Brasileiro 2022 (antes da SAF, ano difícil)
('90000001-2200-0000-0000-000000000010',
 'd0000001-0000-0000-0000-000000000004',
 'b0000000-0000-0000-0000-000000002201',
 2022,'11º lugar',11,
 '{"played":38,"wins":13,"draws":9,"losses":16,"goals_for":45,"goals_against":51,"points":48}'),

-- Internacional — 3º Brasileiro 2022 + Quartas Libertadores
('90000001-2200-0000-0000-000000000011',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002201',
 2022,'3º lugar',3,
 '{"played":38,"wins":19,"draws":11,"losses":8,"goals_for":58,"goals_against":39,"points":68}'),

('90000001-2200-0000-0000-000000000012',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002202',
 2022,'Quartas de Final',NULL,
 '{"played":10,"wins":5,"draws":3,"losses":2,"goals_for":15,"goals_against":10,"points":18}'),

('90000001-2200-0000-0000-000000000013',
 'd0000001-0000-0000-0000-000000000008',
 'b0000000-0000-0000-0000-000000002204',
 2022,'Semifinal',NULL,
 '{"played":10,"wins":5,"draws":2,"losses":3,"goals_for":14,"goals_against":10,"points":17}')

ON CONFLICT (team_id, competition_id, season) DO NOTHING;
