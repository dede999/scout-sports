# ── List matches (empty — no data yet) ───────────────────────────────────────
GET http://localhost:8080/v1/matches

HTTP 200
[Asserts]
jsonpath "$.data" isCollection


# ── List today's matches ──────────────────────────────────────────────────────
GET http://localhost:8080/v1/matches?today=1

HTTP 200
[Asserts]
jsonpath "$.data" isCollection


# ── List live matches ─────────────────────────────────────────────────────────
GET http://localhost:8080/v1/matches?status=live

HTTP 200
[Asserts]
jsonpath "$.data" isCollection


# ── Invalid status is silently ignored (returns all) ─────────────────────────
GET http://localhost:8080/v1/matches?status=invalido

HTTP 200


# ── Get non-existent match returns 404 ───────────────────────────────────────
GET http://localhost:8080/v1/matches/00000000-0000-0000-0000-000000000000

HTTP 404
