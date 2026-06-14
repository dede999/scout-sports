package jwt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	scoutjwt "github.com/scout-app/api/pkg/jwt"
)

func TestCreate(t *testing.T) {
	token, err := scoutjwt.Create("user-123", "secret", time.Hour)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParse(t *testing.T) {
	cases := []struct {
		name    string
		userID  string
		secret  string
		expiry  time.Duration
		wantErr bool
	}{
		{"valid token", "user-abc", "mysecret", time.Hour, false},
		{"expired token", "user-abc", "mysecret", -time.Second, true},
		{"wrong secret", "user-abc", "other", time.Hour, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token, err := scoutjwt.Create(tc.userID, "mysecret", tc.expiry)
			require.NoError(t, err)

			subject, err := scoutjwt.Parse(token, tc.secret)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.userID, subject)
		})
	}
}

func TestParse_Tampered(t *testing.T) {
	token, err := scoutjwt.Create("user-xyz", "secret", time.Hour)
	require.NoError(t, err)

	_, err = scoutjwt.Parse(token+"x", "secret")
	assert.Error(t, err)
}
