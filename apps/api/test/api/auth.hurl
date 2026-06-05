# ── Register (unique email per run) ───────────────────────────────────────────
POST http://localhost:8080/v1/auth/register
Content-Type: application/json
{
  "email": "hurl-{{newUuid}}@scout.app",
  "password": "senha123",
  "display_name": "Hurl Tester",
  "country_code": "BRA"
}

HTTP 201
[Captures]
token: jsonpath "$.data.token"
user_id: jsonpath "$.data.user.id"
user_email: jsonpath "$.data.user.email"

[Asserts]
jsonpath "$.data.user.subscription_tier" == "free"
jsonpath "$.data.user.ads_enabled"       == true
jsonpath "$.data.user.country_code"      == "BRA"
jsonpath "$.data.token"                  isString


# ── Duplicate register returns 409 ────────────────────────────────────────────
POST http://localhost:8080/v1/auth/register
Content-Type: application/json
{
  "email": "{{user_email}}",
  "password": "senha123",
  "display_name": "Duplicado"
}

HTTP 409


# ── Login ─────────────────────────────────────────────────────────────────────
POST http://localhost:8080/v1/auth/login
Content-Type: application/json
{
  "email": "{{user_email}}",
  "password": "senha123"
}

HTTP 200
[Captures]
login_token: jsonpath "$.data.token"

[Asserts]
jsonpath "$.data.user.id" == {{user_id}}


# ── Wrong password returns 401 ────────────────────────────────────────────────
POST http://localhost:8080/v1/auth/login
Content-Type: application/json
{
  "email": "{{user_email}}",
  "password": "errado"
}

HTTP 401


# ── Me (authenticated) ────────────────────────────────────────────────────────
GET http://localhost:8080/v1/auth/me
Authorization: Bearer {{token}}

HTTP 200
[Asserts]
jsonpath "$.data.id"    == {{user_id}}
jsonpath "$.data.email" == {{user_email}}


# ── Me without token returns 401 ──────────────────────────────────────────────
GET http://localhost:8080/v1/auth/me

HTTP 401


# ── Me with garbage token returns 401 ─────────────────────────────────────────
GET http://localhost:8080/v1/auth/me
Authorization: Bearer token.invalido.aqui

HTTP 401


# ── Delete account (LGPD — direito ao esquecimento) ───────────────────────────
DELETE http://localhost:8080/v1/auth/me
Authorization: Bearer {{token}}

HTTP 204


# ── After deletion, me returns 401 (token still valid but user gone) ──────────
GET http://localhost:8080/v1/auth/me
Authorization: Bearer {{token}}

HTTP 404
