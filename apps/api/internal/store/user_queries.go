package store

const sqlUserCreate = `
	INSERT INTO users (email, password_hash, display_name, country_code)
	VALUES ($1, $2, $3, $4)
	RETURNING id, email, display_name, subscription_tier, ads_enabled,
	          country_code, email_verified, created_at
`

const sqlUserByEmail = `
	SELECT id, email, display_name, password_hash, subscription_tier,
	       ads_enabled, country_code, email_verified, created_at
	FROM users WHERE email = $1
`

const sqlUserByID = `
	SELECT id, email, display_name, subscription_tier,
	       ads_enabled, country_code, email_verified, created_at
	FROM users WHERE id = $1
`

const sqlUserDelete = `DELETE FROM users WHERE id = $1`
