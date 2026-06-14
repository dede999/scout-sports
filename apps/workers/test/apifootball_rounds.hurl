# Verifica quais rounds cada competição expõe no api-football.
# Objetivo: confirmar se rodadas preliminares/qualificatórias estão misturadas
# no mesmo competition ID ou ficam num ID separado.
#
# Uso:
#   hurl --variable API_KEY=$API_FOOTBALL_KEY apps/workers/test/apifootball_rounds.hurl

# ── UEFA Champions League (id=2) ──────────────────────────────────────────────
# Se aparecer "Qualifying" → estão no mesmo ID; SkipRoundPrefixes é necessário.
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 2
season: 2024

HTTP 200
[Asserts]
jsonpath "$.results" > 0
jsonpath "$.response" isCollection

# ── UEFA Europa League (id=3) ─────────────────────────────────────────────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 3
season: 2024

HTTP 200
[Asserts]
jsonpath "$.results" > 0

# ── UEFA Conference League (id=848) — verificar se este é o ID correto ────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 848
season: 2024

HTTP 200
[Asserts]
jsonpath "$.results" > 0

# ── Copa Libertadores (id=13) ─────────────────────────────────────────────────
# Se aparecer "Preliminary Stage", "First Stage" → SkipRoundPrefixes necessário.
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 13
season: 2025

HTTP 200
[Asserts]
jsonpath "$.results" > 0

# ── Copa Sul-Americana (id=11) ────────────────────────────────────────────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 11
season: 2025

HTTP 200
[Asserts]
jsonpath "$.results" > 0

# ── CONCACAF Champions Cup (id=26) — temporada 2024 e 2025 ──────────────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 26
season: 2024

HTTP 200


GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 26
season: 2025

HTTP 200

# ── AFC Champions League Elite (id=17) ───────────────────────────────────────
# ID incerto para o novo formato 2024+; results=0 indica ID errado.
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 17
season: 2024

HTTP 200

# ── AFC Champions League 2 (id=18) ───────────────────────────────────────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 18
season: 2024

HTTP 200

# ── CAF Champions League (id=12) ─────────────────────────────────────────────
GET https://v3.football.api-sports.io/fixtures/rounds
x-apisports-key: {{API_KEY}}
[QueryStringParams]
league: 12
season: 2024

HTTP 200
[Asserts]
jsonpath "$.results" > 0