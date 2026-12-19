package jwt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/jwt"
)

func TestRS256_GenerateParseAndJWKS(t *testing.T) {
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	assert.NoError(t, err)

	mgr := jwt.NewRSAManager(privKey, pubKey, "https://api.flex-inventory.com", "https://api.flex-inventory.com")
	assert.NotEmpty(t, mgr.KeyID())

	jwks := mgr.JWKS()
	assert.Len(t, jwks.Keys, 1)
	assert.Equal(t, "RSA", jwks.Keys[0].Kty)
	assert.Equal(t, "RS256", jwks.Keys[0].Alg)
	assert.Equal(t, mgr.KeyID(), jwks.Keys[0].Kid)
	assert.NotEmpty(t, jwks.Keys[0].N)
	assert.NotEmpty(t, jwks.Keys[0].E)

	payload := jwt.TokenPayload{
		UserID:   "user-123",
		Email:    "kasir@flex-inventory.com",
		Name:     "Budi Santoso",
		Role:     "CASHIER",
		ShiftID:  "shift-xyz",
		Duration: 1 * time.Hour,
	}

	tokenStr, err := mgr.GenerateToken(payload)
	assert.NoError(t, err)

	claims, err := mgr.ParseToken(tokenStr)
	assert.NoError(t, err)
	assert.Equal(t, payload.UserID, claims.Subject)
	assert.Equal(t, payload.UserID, claims.UserID)
	assert.Equal(t, payload.Role, claims.Role)
	assert.Equal(t, payload.ShiftID, claims.ShiftID)
}

func TestRS256_ExpiredToken(t *testing.T) {
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	assert.NoError(t, err)

	mgr := jwt.NewRSAManager(privKey, pubKey, "iss", "aud")

	tokenStr, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "user-123",
		Duration: -1 * time.Second,
	})
	assert.NoError(t, err)

	_, err = mgr.ParseToken(tokenStr)
	assert.ErrorIs(t, err, jwt.ErrTokenExpired)
}
