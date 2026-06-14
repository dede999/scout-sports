package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserStore(t *testing.T) {
	cleanupTables(t, "users")
	s := NewUserStore(testPool)
	ctx := context.Background()

	t.Run("create and retrieve by email", func(t *testing.T) {
		u, err := s.Create(ctx, "alice@example.com", "hash", "Alice", "BR")
		require.NoError(t, err)
		assert.NotEmpty(t, u.ID)
		assert.Equal(t, "alice@example.com", u.Email)
		assert.Equal(t, "free", u.SubscriptionTier)

		got, hash, err := s.GetByEmail(ctx, "alice@example.com")
		require.NoError(t, err)
		assert.Equal(t, u.ID, got.ID)
		assert.Equal(t, "hash", hash)
	})

	t.Run("duplicate email returns conflict", func(t *testing.T) {
		_, err := s.Create(ctx, "alice@example.com", "h2", "Alice2", "BR")
		assert.Error(t, err)
	})

	t.Run("get by ID", func(t *testing.T) {
		u, err := s.Create(ctx, "bob@example.com", "h3", "Bob", "US")
		require.NoError(t, err)

		got, err := s.GetByID(ctx, u.ID)
		require.NoError(t, err)
		assert.Equal(t, "bob@example.com", got.Email)
	})

	t.Run("delete removes user", func(t *testing.T) {
		u, err := s.Create(ctx, "carol@example.com", "h4", "Carol", "BR")
		require.NoError(t, err)

		require.NoError(t, s.Delete(ctx, u.ID))

		_, err = s.GetByID(ctx, u.ID)
		assert.Error(t, err)
	})
}
