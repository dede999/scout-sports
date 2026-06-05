package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/scout-app/api/internal/domain"
)

type UserStore struct {
	db *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(ctx context.Context, email, hash, displayName, countryCode string) (*domain.User, error) {
	var u domain.User
	err := s.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, display_name, country_code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, display_name, subscription_tier, ads_enabled,
		          country_code, email_verified, created_at
	`, email, hash, displayName, countryCode).Scan(
		&u.ID, &u.Email, &u.DisplayName,
		&u.SubscriptionTier, &u.AdsEnabled,
		&u.CountryCode, &u.EmailVerified, &u.CreatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrConflict
		}
		return nil, err
	}
	return &u, nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*domain.User, string, error) {
	var u domain.User
	var hash string
	err := s.db.QueryRow(ctx, `
		SELECT id, email, display_name, password_hash, subscription_tier,
		       ads_enabled, country_code, email_verified, created_at
		FROM users WHERE email = $1
	`, email).Scan(
		&u.ID, &u.Email, &u.DisplayName, &hash,
		&u.SubscriptionTier, &u.AdsEnabled,
		&u.CountryCode, &u.EmailVerified, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", domain.ErrNotFound
	}
	return &u, hash, err
}

func (s *UserStore) Delete(ctx context.Context, id string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *UserStore) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User
	err := s.db.QueryRow(ctx, `
		SELECT id, email, display_name, subscription_tier,
		       ads_enabled, country_code, email_verified, created_at
		FROM users WHERE id = $1
	`, id).Scan(
		&u.ID, &u.Email, &u.DisplayName,
		&u.SubscriptionTier, &u.AdsEnabled,
		&u.CountryCode, &u.EmailVerified, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &u, err
}
